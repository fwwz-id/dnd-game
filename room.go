package main

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/fwwz-id/dnd-game/game"
)

// room is a game that is open right now. Its lock guards the whole game. A party
// that is taking its turn is busy, and the lock is free while its narrator
// writes or a die waits for a tap, so that another party can play meanwhile.
type room struct {
	mu      sync.Mutex
	game    *game.Game
	changed chan struct{}     // closed and replaced on every change
	views   map[string][]byte // what each player sees
	taps    map[string]func() // for players who should tap a die now
}

// take claims the player's party for one action. The caller holds the lock.
func (r *room) take(player string) (*game.Party, *game.Seat, error) {
	p, s, err := r.game.Find(player)
	if err == nil && p.Busy {
		err = fail(409, "The narrator is speaking. One moment.")
	}
	if err != nil {
		return nil, nil, err
	}
	p.Busy = true
	return p, s, nil
}

// publish shows everyone the game as it is now. The caller holds the lock.
func (r *room) publish() {
	r.views = map[string][]byte{}
	for _, p := range r.game.Parties {
		for _, s := range p.Seats {
			r.views[s.ID] = p.View(s.ID)
		}
	}
	r.wake()
}

func (r *room) wake() {
	close(r.changed)
	r.changed = make(chan struct{})
}

// unlocked lets others play while this party waits for something slow.
func (r *room) unlocked(slow func()) {
	r.mu.Unlock()
	defer r.mu.Lock()
	slow()
}

// wait shows the party's waiting roll until its player taps. The caller holds the lock.
func (r *room) wait(p *game.Party, limit time.Duration, closing <-chan struct{}) (did bool) {
	player, tapped := p.Roll.ID, make(chan struct{})
	r.taps[player] = func() { close(tapped) }
	defer delete(r.taps, player)
	r.publish()
	r.unlocked(func() {
		select {
		case <-tapped:
			did = true
		case <-time.After(limit):
		case <-closing:
		}
	})
	return did
}

func (r *room) tap(player string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	tap := r.taps[player]
	if tap == nil {
		return fail(400, "There is nothing to roll now.")
	}
	delete(r.taps, player)
	tap()
	return nil
}

func (a *app) room(code string) (*room, error) {
	code = strings.ToUpper(code)
	a.mu.Lock()
	defer a.mu.Unlock()
	if r := a.rooms[code]; r != nil {
		return r, nil
	}
	g, err := a.store.game(code)
	if err != nil {
		return nil, err
	}
	// shortcut: open games stay in memory until a restart, about 100 KB each; drop idle ones if there are ever thousands.
	r := &room{game: g, changed: make(chan struct{}), taps: map[string]func(){}}
	r.publish()
	a.rooms[code] = r
	return r, nil
}

// act plays one action for a party the caller has taken, and gives the party back. The caller holds the lock.
func (a *app) act(r *room, u user, p *game.Party, seat *game.Seat, act game.Action) (err error) {
	g := r.game
	playing := g.Status == "playing"
	defer func() {
		if e := recover(); e != nil {
			err = fmt.Errorf("panic: %v", e)
		}
		p.Finish()
		// After the story ends its heroes may be off on another one, so leave the roster alone.
		if saveErr := a.store.saveGame(g, playing); saveErr != nil {
			log.Printf("%s: saving: %v", g.Code, saveErr)
		}
		r.publish()
	}()
	p.Wait = func() bool { return r.wait(p, a.rollWait, a.closing) }
	r.publish()
	var narrate game.Narrate
	if a.ai != nil {
		narrate = func(ctx context.Context, system, prompt string, tools []game.Tool, tell func(string, bool)) (err error) {
			if !a.spent.allow(u.ID, a.dailyTurns, 24*time.Hour) {
				return oops("You have reached today’s narration limit.", "daily limit")
			}
			for i, t := range tools {
				tools[i].Run = func(input []byte) (string, error) {
					r.mu.Lock()
					defer r.mu.Unlock()
					return t.Run(input)
				}
			}
			r.unlocked(func() {
				err = a.ai.narrate(ctx, system, prompt, tools, func(part string, done bool) {
					r.mu.Lock()
					defer r.mu.Unlock()
					tell(part, done)
				})
			})
			return err
		}
	}
	onChange := func() {
		p.Speech = ""
		r.publish()
	}
	// The turn goes on when the player's phone loses its connection.
	err = p.Run(context.Background(), seat, act, narrate, onChange, func(text string) {
		p.Speech = text
		r.wake()
	})
	var ne *game.NarratorError
	if errors.As(err, &ne) {
		log.Printf("%s: narrator: %v", g.Code, ne.Err)
		return fail(502, ne.Friendly)
	}
	return err
}

// later plays an opening scene without making the player wait for it. The caller holds the lock.
func (a *app) later(r *room, u user, p *game.Party, seat *game.Seat, kind string) {
	r.publish() // before the reply, so no phone sees an idle table in between
	a.turns.Go(func() {
		r.mu.Lock()
		defer r.mu.Unlock()
		if err := a.act(r, u, p, seat, game.Action{Type: kind}); err != nil {
			log.Printf("%s: %s: %v", r.game.Code, kind, err)
		}
	})
}

// stream sends the game to one player whenever it changes. A slow phone skips to the latest state.
func (a *app) stream(w http.ResponseWriter, req *http.Request, r *room, player string) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	out := http.NewResponseController(w)
	beat := time.NewTicker(25 * time.Second)
	defer beat.Stop()
	var view []byte
	var speech string
	for {
		r.mu.Lock()
		nextView, nextSpeech, changed := r.views[player], "", r.changed
		if p, _, err := r.game.Find(player); err == nil {
			nextSpeech = p.Speech
		}
		r.mu.Unlock()
		if nextView == nil {
			return // they left the game
		}
		if !bytes.Equal(view, nextView) {
			speech = "" // phones forget the speech when the game changes
			fmt.Fprintf(w, "event: game\ndata: %s\n\n", nextView)
		}
		if speech != nextSpeech && nextSpeech != "" {
			data, _ := json.Marshal(map[string]string{"text": nextSpeech})
			fmt.Fprintf(w, "event: speak\ndata: %s\n\n", data)
		}
		view, speech = nextView, nextSpeech
		if out.Flush() != nil {
			return
		}
		select {
		case <-changed:
		case <-beat.C:
			fmt.Fprint(w, ": hi\n\n")
		case <-req.Context().Done():
			return
		case <-a.closing:
			return
		}
	}
}
