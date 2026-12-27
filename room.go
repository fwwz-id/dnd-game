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

// room is a game that is open right now. Whoever takes the room owns its game
// until they give it back. Everyone else only reads the last published view.
type room struct {
	game *game.Game

	mu      sync.Mutex
	taken   bool
	changed chan struct{} // closed and replaced on every change
	view    []byte
	speech  string        // what the narrator has said so far this turn
	roller  string        // the player who should tap a die now
	tapped  chan struct{} // closed when they do
}

func (r *room) take() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.taken {
		return fail(409, "The narrator is speaking. One moment.")
	}
	r.taken = true
	return nil
}

// publish shows the game to everyone, and with done also gives the room back.
func (r *room) publish(done bool) {
	r.game.Busy = !done
	view := r.game.View()
	r.mu.Lock()
	defer r.mu.Unlock()
	r.view, r.speech, r.taken = view, "", !done
	r.wake()
}

func (r *room) speak(text string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.speech = text
	r.wake()
}

// wait shows the game with its waiting roll until the player taps.
func (r *room) wait(limit time.Duration, closing <-chan struct{}) bool {
	tapped := make(chan struct{})
	r.mu.Lock()
	r.roller, r.tapped = r.game.Roll.ID, tapped
	r.mu.Unlock()
	r.publish(false)
	select {
	case <-tapped:
		return true
	case <-time.After(limit):
	case <-closing:
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.roller = ""
	return false
}

func (r *room) tap(player string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.roller != player {
		return fail(400, "There is nothing to roll now.")
	}
	r.roller = ""
	close(r.tapped)
	return nil
}

func (r *room) wake() {
	close(r.changed)
	r.changed = make(chan struct{})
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
	r := &room{game: g, changed: make(chan struct{})}
	r.publish(true)
	a.rooms[code] = r
	return r, nil
}

// act plays one action in a room the caller has taken, and gives the room back.
func (a *app) act(r *room, u user, seat *game.Seat, act game.Action) (err error) {
	g := r.game
	playing := g.Status == "playing"
	defer func() {
		if p := recover(); p != nil {
			err = fmt.Errorf("panic: %v", p)
		}
		// After the story ends its heroes may be off on another one, so leave the roster alone.
		if saveErr := a.store.saveGame(g, playing); saveErr != nil {
			log.Printf("%s: saving: %v", g.Code, saveErr)
		}
		r.publish(true)
	}()
	g.Wait = func() bool { return r.wait(a.rollWait, a.closing) }
	r.publish(false)
	var narrate game.Narrate
	if a.ai != nil {
		narrate = func(ctx context.Context, system, prompt string, tools []game.Tool, tell func(string, bool)) error {
			if !a.spent.allow(u.ID, a.dailyTurns, 24*time.Hour) {
				return oops("You have reached today’s narration limit.", "daily limit")
			}
			return a.ai.narrate(ctx, system, prompt, tools, tell)
		}
	}
	// The turn goes on when the player's phone loses its connection.
	err = g.Run(context.Background(), seat, act, narrate, func() { r.publish(false) }, r.speak)
	var ne *game.NarratorError
	if errors.As(err, &ne) {
		log.Printf("%s: narrator: %v", g.Code, ne.Err)
		return fail(502, ne.Friendly)
	}
	return err
}

// later plays an opening scene without making the player wait for it.
func (a *app) later(r *room, u user, seat *game.Seat, kind string) {
	r.publish(false) // before the reply, so no phone sees an idle table in between
	a.turns.Go(func() {
		if err := a.act(r, u, seat, game.Action{Type: kind}); err != nil {
			log.Printf("%s: %s: %v", r.game.Code, kind, err)
		}
	})
}

// stream sends the game to one player whenever it changes. A slow phone skips to the latest state.
func (a *app) stream(w http.ResponseWriter, req *http.Request, r *room) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	out := http.NewResponseController(w)
	beat := time.NewTicker(25 * time.Second)
	defer beat.Stop()
	var view []byte
	var speech string
	for {
		r.mu.Lock()
		nextView, nextSpeech, changed := r.view, r.speech, r.changed
		r.mu.Unlock()
		if !bytes.Equal(view, nextView) {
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
