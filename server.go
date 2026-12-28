package main

import (
	"context"
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/json/v2"
	"errors"
	"io"
	"io/fs"
	"log"
	"net"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/fwwz-id/dnd-game/game"
)

type app struct {
	store      *store
	ai         *narrator // nil in practice mode
	invite     string
	dailyTurns int
	rollWait   time.Duration // for a player to tap their die

	mu      sync.Mutex // guards rooms
	rooms   map[string]*room
	tries   limiter
	spent   limiter
	turns   sync.WaitGroup // openings that play in the background
	closing chan struct{}
}

func newApp(s *store, ai *narrator, invite string, dailyTurns int) *app {
	return &app{store: s, ai: ai, invite: invite, dailyTurns: dailyTurns, rollWait: 20 * time.Second, rooms: map[string]*room{}, closing: make(chan struct{})}
}

// failure is an error with a status and a text that is safe to show.
type failure struct {
	status  int
	message string
}

func (f failure) Error() string { return f.message }

func fail(status int, message string) error { return failure{status, message} }

// limiter counts events per key in a time window.
type limiter struct {
	mu   sync.Mutex
	keys map[string]*window
}

type window struct {
	n     int
	until time.Time
}

func (l *limiter) allow(key string, most int, span time.Duration) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	w := l.keys[key]
	if w == nil || now.After(w.until) {
		if l.keys == nil || len(l.keys) > 5000 {
			l.keys = map[string]*window{}
		}
		w = &window{until: now.Add(span)}
		l.keys[key] = w
	}
	w.n++
	return w.n <= most
}

func newPassword(password string, salt []byte) []byte {
	key, err := pbkdf2.Key(sha256.New, password, salt, 600_000, 32)
	if err != nil {
		panic(err) // only for impossible key lengths
	}
	return key
}

const month = 30 * 24 * time.Hour

func (a *app) signIn(w http.ResponseWriter, r *http.Request, u user) (any, error) {
	token := rand.Text()
	if err := a.store.exec("DELETE FROM sessions WHERE expires<?", time.Now().Unix()); err != nil {
		return nil, err
	}
	if err := a.store.exec("INSERT INTO sessions VALUES (?,?,?)", token, u.ID, time.Now().Add(month).Unix()); err != nil {
		return nil, err
	}
	http.SetCookie(w, &http.Cookie{Name: "dn", Value: token, Path: "/", HttpOnly: true, SameSite: http.SameSiteLaxMode, MaxAge: int(month.Seconds()), Secure: r.Header.Get("X-Forwarded-Proto") == "https"})
	return map[string]user{"user": u}, nil
}

func (a *app) user(r *http.Request) (user, error) {
	c, err := r.Cookie("dn")
	if err != nil {
		return user{}, fail(401, "Please sign in.")
	}
	u, err := a.store.userBySession(c.Value)
	if errors.Is(err, sql.ErrNoRows) {
		err = fail(401, "Please sign in.")
	}
	return u, err
}

// clientIP trusts the last forwarded address, because only Caddy can reach this server.
func clientIP(r *http.Request) string {
	if f := r.Header.Get("X-Forwarded-For"); f != "" {
		return strings.TrimSpace(f[strings.LastIndex(f, ",")+1:])
	}
	host, _, _ := net.SplitHostPort(r.RemoteAddr)
	return host
}

var playerName = regexp.MustCompile(`^[\p{L}\p{N} _.-]{2,24}$`)

type heroView struct {
	*game.Hero
	Sheet   *game.Sheet     `json:"sheet"`
	Choices []game.Decision `json:"choices"`
}

func viewHero(h *game.Hero) heroView { return heroView{h, game.NewSheet(h, nil), h.Decisions(true)} }

// heroCard is a hero on the list of games.
type heroCard struct {
	Name    string `json:"name"`
	Species string `json:"species"`
	Cls     string `json:"cls"`
	Look    int    `json:"look"`
	Level   int    `json:"level"`
	Mine    bool   `json:"mine"`
}

type gameCard struct {
	Code    string     `json:"code"`
	Title   string     `json:"title"`
	Theme   string     `json:"theme"`
	Status  string     `json:"status"`
	Place   string     `json:"place"`
	Updated int64      `json:"updated"`
	Heroes  []heroCard `json:"heroes"`
}

// freeHero loads a hero who is not in the middle of another adventure. Two
// running games would overwrite each other's experience and gold.
func (a *app) freeHero(u user, id string) (*game.Hero, error) {
	h, err := a.store.hero(u.ID, id)
	if err != nil {
		return nil, err
	}
	games, err := a.store.games(u.ID)
	if err != nil {
		return nil, err
	}
	for _, g := range games {
		if _, s, err := g.Find(u.ID); err == nil && s.Hero.ID == id && g.Status == "playing" {
			return nil, fail(400, "This hero is already on an adventure. Finish or leave it first.")
		}
	}
	return h, nil
}

func placeOf(g *game.Game, player string) string {
	p, _, err := g.Find(player)
	if err != nil {
		return ""
	}
	return p.PlaceName()
}

func newCode() string {
	text := strings.Map(func(c rune) rune {
		if strings.ContainsRune("IO", c) { // easy to misread
			return -1
		}
		return c
	}, rand.Text())
	if len(text) < 5 {
		return newCode()
	}
	return text[:5]
}

type empty struct{}

// handler answers with JSON. The body is only read for POST requests.
type handler func(w http.ResponseWriter, r *http.Request, u user, read func(any) error) (any, error)

func (a *app) handle(open bool, h handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u, err := a.user(r)
		var out any
		if err == nil || open {
			out, err = h(w, r, u, func(v any) error {
				data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 50_000))
				if err != nil {
					return fail(413, "Too much.")
				}
				if len(data) > 0 && json.Unmarshal(data, v) != nil {
					return fail(400, "Bad request.")
				}
				return nil
			})
		}
		status := 200
		if err != nil {
			var f failure
			var rule game.RuleError
			switch {
			case errors.As(err, &f):
			case errors.As(err, &rule):
				f = failure{400, string(rule)}
			default:
				log.Printf("%s %s: %v", r.Method, r.URL.Path, err)
				f = failure{500, "Something went wrong."}
			}
			status, out = f.status, map[string]string{"error": f.message}
		} else if out == nil {
			return // the handler already answered
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		json.MarshalWrite(w, out)
	}
}

func (a *app) routes(static fs.FS) http.Handler {
	mux := http.NewServeMux()
	api := func(pattern string, h handler) {
		method, path, _ := strings.Cut(pattern, " ")
		mux.HandleFunc(method+" /api/"+path, a.handle(false, h))
	}

	/* ---------- accounts ---------- */
	mux.HandleFunc("GET /api/me", a.handle(true, func(w http.ResponseWriter, r *http.Request, u user, _ func(any) error) (any, error) {
		out := map[string]any{"user": nil, "narrator": "practice", "needsInvite": a.invite != ""}
		if u.ID != "" {
			out["user"] = u
		}
		if a.ai != nil {
			out["narrator"] = "ai"
		}
		return out, nil
	}))
	type login struct {
		Name     string `json:"name"`
		Password string `json:"password"`
		Invite   string `json:"invite"`
	}
	account := func(h func(http.ResponseWriter, *http.Request, login) (any, error)) http.HandlerFunc {
		return a.handle(true, func(w http.ResponseWriter, r *http.Request, _ user, read func(any) error) (any, error) {
			if !a.tries.allow(clientIP(r), 20, 10*time.Minute) {
				return nil, fail(429, "Too many tries. Wait ten minutes.")
			}
			var in login
			if err := read(&in); err != nil {
				return nil, err
			}
			in.Name = strings.TrimSpace(in.Name)
			return h(w, r, in)
		})
	}
	mux.HandleFunc("POST /api/signup", account(func(w http.ResponseWriter, r *http.Request, in login) (any, error) {
		switch {
		case a.invite != "" && subtle.ConstantTimeCompare([]byte(strings.TrimSpace(in.Invite)), []byte(a.invite)) == 0:
			return nil, fail(403, "That invite code is not right. Ask whoever runs this server.")
		case !playerName.MatchString(in.Name):
			return nil, fail(400, "Pick a player name of 2 to 24 letters or numbers.")
		case len(in.Password) < 8 || len(in.Password) > 200:
			return nil, fail(400, "Use a password of at least 8 characters.")
		}
		u, salt := user{rand.Text(), in.Name}, []byte(rand.Text())
		res, err := a.store.db.Exec("INSERT INTO users VALUES (?,?,?,?) ON CONFLICT(name) DO NOTHING", u.ID, u.Name, salt, newPassword(in.Password, salt))
		if err != nil {
			return nil, err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return nil, fail(409, "That player name is taken.")
		}
		return a.signIn(w, r, u)
	}))
	mux.HandleFunc("POST /api/login", account(func(w http.ResponseWriter, r *http.Request, in login) (any, error) {
		var u user
		var salt, pass []byte
		err := a.store.db.QueryRow("SELECT id, name, salt, pass FROM users WHERE name=?", in.Name).Scan(&u.ID, &u.Name, &salt, &pass)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return nil, err
		}
		// Unknown names take as long as wrong passwords, so nobody can find out who plays here.
		got := newPassword(in.Password[:min(200, len(in.Password))], salt)
		if subtle.ConstantTimeCompare(got, pass) == 0 {
			return nil, fail(401, "Wrong player name or password.")
		}
		return a.signIn(w, r, u)
	}))
	api("POST logout", func(w http.ResponseWriter, r *http.Request, _ user, _ func(any) error) (any, error) {
		c, _ := r.Cookie("dn") // there is one, or nobody would be signed in
		http.SetCookie(w, &http.Cookie{Name: "dn", Path: "/", MaxAge: -1})
		return empty{}, a.store.exec("DELETE FROM sessions WHERE token=?", c.Value)
	})

	/* ---------- heroes ---------- */
	api("GET heroes", func(_ http.ResponseWriter, _ *http.Request, u user, _ func(any) error) (any, error) {
		heroes, err := a.store.heroes(u.ID)
		out := make([]heroView, len(heroes))
		for i, h := range heroes {
			out[i] = viewHero(h)
		}
		return out, err
	})
	build := func(read func(any) error) (*game.Hero, error) {
		var c game.Hero
		if err := read(&c); err != nil {
			return nil, err
		}
		return game.BuildHero(c)
	}
	api("POST heroes", func(_ http.ResponseWriter, _ *http.Request, u user, read func(any) error) (any, error) {
		h, err := build(read)
		if err != nil {
			return nil, err
		}
		have, err := a.store.heroes(u.ID)
		if err != nil {
			return nil, err
		}
		if len(have) >= 30 {
			return nil, fail(400, "Your roster is full. Retire a hero first.")
		}
		h.ID = rand.Text()
		return viewHero(h), a.store.addHero(u.ID, h)
	})
	api("POST heroes/{id}/choose", func(_ http.ResponseWriter, r *http.Request, u user, read func(any) error) (any, error) {
		var in struct {
			ID    string   `json:"id"`
			Picks []string `json:"picks"`
		}
		if err := read(&in); err != nil {
			return nil, err
		}
		h, err := a.freeHero(u, r.PathValue("id"))
		if err != nil {
			return nil, err
		}
		if err := h.Choose(in.ID, in.Picks, true); err != nil {
			return nil, err
		}
		return viewHero(h), a.store.saveHero(u.ID, h)
	})
	// The sheet of a hero who is still being made.
	api("POST preview", func(_ http.ResponseWriter, _ *http.Request, _ user, read func(any) error) (any, error) {
		h, err := build(read)
		if err != nil {
			return nil, err
		}
		return game.NewSheet(h, nil), nil
	})
	api("DELETE heroes/{id}", func(_ http.ResponseWriter, r *http.Request, u user, _ func(any) error) (any, error) {
		return empty{}, a.store.exec("DELETE FROM heroes WHERE id=? AND user=?", r.PathValue("id"), u.ID)
	})

	/* ---------- adventures ---------- */
	api("GET adventures", func(_ http.ResponseWriter, _ *http.Request, _ user, _ func(any) error) (any, error) {
		all, err := a.store.adventures()
		out := make([]game.Summary, len(all))
		for i, adv := range all {
			out[i] = adv.Summary()
		}
		return out, err
	})
	api("POST adventures", func(_ http.ResponseWriter, r *http.Request, u user, read func(any) error) (any, error) {
		var in struct {
			Idea  string `json:"idea"`
			Level int    `json:"level"`
		}
		if err := read(&in); err != nil {
			return nil, err
		}
		idea := []rune(strings.TrimSpace(strings.NewReplacer("<", "", ">", "").Replace(in.Idea)))
		switch {
		case a.ai == nil:
			return nil, fail(400, "Writing new adventures needs the AI narrator. Set one up on the server.")
		case len(idea) < 4:
			return nil, fail(400, "Give the narrator an idea to work with.")
		case !a.spent.allow("write:"+u.ID, 10, 24*time.Hour):
			return nil, fail(429, "That is enough new adventures for today.")
		}
		adv, err := a.ai.write(context.WithoutCancel(r.Context()), string(idea[:min(500, len(idea))]), "c"+rand.Text(), min(5, max(1, in.Level)))
		if err != nil {
			log.Printf("writing an adventure: %v", err)
			var ne *game.NarratorError
			if errors.As(err, &ne) {
				return nil, fail(502, ne.Friendly)
			}
			return nil, err
		}
		data, err := json.Marshal(adv)
		if err != nil {
			return nil, err
		}
		return adv.Summary(), a.store.exec("INSERT INTO adventures VALUES (?,?,?)", adv.ID, data, time.Now().UnixMilli())
	})

	/* ---------- games ---------- */
	api("GET games", func(_ http.ResponseWriter, _ *http.Request, u user, _ func(any) error) (any, error) {
		games, err := a.store.games(u.ID)
		out := make([]gameCard, len(games))
		for i, g := range games {
			out[i] = gameCard{Code: g.Code, Title: g.Title, Theme: g.Adventure.Theme, Status: g.Status, Place: placeOf(g, u.ID), Updated: g.Updated}
			for _, s := range g.Everyone() {
				h := s.Hero
				out[i].Heroes = append(out[i].Heroes, heroCard{h.Name, h.Species, h.Cls, h.Look, h.Level, s.ID == u.ID})
			}
		}
		return out, err
	})
	api("POST games", func(_ http.ResponseWriter, _ *http.Request, u user, read func(any) error) (any, error) {
		var in struct {
			HeroID      string `json:"heroId"`
			AdventureID string `json:"adventureId"`
			Lang        string `json:"lang"`
		}
		if err := read(&in); err != nil {
			return nil, err
		}
		h, err := a.freeHero(u, in.HeroID)
		if err != nil {
			return nil, err
		}
		all, err := a.store.adventures()
		if err != nil {
			return nil, err
		}
		i := slices.IndexFunc(all, func(adv *game.Adventure) bool { return adv.ID == in.AdventureID })
		if i < 0 {
			return nil, fail(400, "Choose an adventure.")
		}
		if in.Lang != game.Indonesian {
			in.Lang = "English"
		}
		seat := game.NewSeat(h, u.ID, u.Name)
		g := game.NewGame(newCode(), all[i], in.Lang, seat)
		for { // a code that is not in use
			if _, err := a.store.game(g.Code); err != nil {
				break
			}
			g.Code = newCode()
		}
		g.Parties[0].Stuck = true // until the opening is told, so a restart in between offers to try again
		if err := a.store.saveGame(g, false); err != nil {
			return nil, err
		}
		r, err := a.room(g.Code)
		if err != nil {
			return nil, err
		}
		r.mu.Lock()
		defer r.mu.Unlock()
		p, seat, err := r.take(u.ID)
		if err != nil {
			return nil, err
		}
		a.later(r, u, p, seat, "begin")
		return map[string]string{"code": g.Code}, nil
	})
	// member finds the room of a game the player sits in.
	member := func(r *http.Request, u user) (*room, error) {
		room, err := a.room(r.PathValue("code"))
		if err == nil && !a.store.seated(room.game.Code, u.ID) {
			err = fail(403, "You are not in this game.")
		}
		return room, err
	}
	api("GET games/{code}/stream", func(w http.ResponseWriter, r *http.Request, u user, _ func(any) error) (any, error) {
		room, err := member(r, u)
		if err != nil {
			return nil, err
		}
		a.stream(w, r, room, u.ID)
		return nil, nil
	})
	api("POST games/{code}/join", func(_ http.ResponseWriter, r *http.Request, u user, read func(any) error) (any, error) {
		var in struct {
			HeroID string `json:"heroId"`
		}
		if err := read(&in); err != nil {
			return nil, err
		}
		// Codes are short, so guessing is limited.
		if !a.tries.allow("join:"+u.ID, 30, 10*time.Minute) {
			return nil, fail(429, "Too many tries. Wait ten minutes.")
		}
		room, err := a.room(r.PathValue("code"))
		if err != nil {
			return nil, err
		}
		done := map[string]string{"code": room.game.Code}
		if a.store.seated(room.game.Code, u.ID) {
			return done, nil
		}
		h, err := a.freeHero(u, in.HeroID)
		if err != nil {
			return nil, err
		}
		room.mu.Lock()
		defer room.mu.Unlock()
		g := room.game
		switch all := g.Everyone(); {
		case g.Status != "playing":
			return nil, fail(400, "That adventure has ended.")
		case len(all) == 0:
			return nil, fail(404, "No game with that code.")
		case len(all) >= 5:
			return nil, fail(400, "That party is full.")
		}
		// While they are split up, a newcomer joins the first party with a quiet moment.
		i := slices.IndexFunc(g.Parties, func(p *game.Party) bool { return !p.Busy && p.Combat == nil })
		if i < 0 {
			if slices.ContainsFunc(g.Parties, func(p *game.Party) bool { return p.Busy }) {
				return nil, fail(409, "The narrator is speaking. One moment.")
			}
			return nil, fail(400, "They are in the middle of a fight. Join when it is over.")
		}
		p, seat := g.Parties[i], game.NewSeat(h, u.ID, u.Name)
		p.Seats = append(p.Seats, seat)
		if err := a.store.saveGame(g, true); err != nil {
			p.Seats = p.Seats[:len(p.Seats)-1]
			return nil, err
		}
		p.Busy = true
		a.later(room, u, p, seat, "join")
		return done, nil
	})
	// turn plays an action for the player, or for the hero of their party that pick chooses.
	turn := func(r *http.Request, u user, act game.Action, pick func(*game.Party) (*game.Seat, error)) (any, error) {
		room, err := member(r, u)
		if err != nil {
			return nil, err
		}
		room.mu.Lock()
		defer room.mu.Unlock()
		p, seat, err := room.take(u.ID)
		if err != nil {
			return nil, err
		}
		if pick != nil {
			if seat, err = pick(p); err != nil {
				p.Busy = false
				return nil, err
			}
		}
		return empty{}, a.act(room, u, p, seat, act)
	}
	api("POST games/{code}/act", func(_ http.ResponseWriter, r *http.Request, u user, read func(any) error) (any, error) {
		var act game.Action
		if err := read(&act); err != nil {
			return nil, err
		}
		if act.Type == "begin" || act.Type == "join" {
			return nil, fail(400, "Unknown action.")
		}
		if act.Type == "roll" { // the turn that waits for it holds the party
			room, err := member(r, u)
			if err != nil {
				return nil, err
			}
			return empty{}, room.tap(u.ID)
		}
		return turn(r, u, act, nil)
	})
	// Skips a player who put the phone down on their turn. Any party member may do it.
	api("POST games/{code}/skip", func(_ http.ResponseWriter, r *http.Request, u user, _ func(any) error) (any, error) {
		return turn(r, u, game.Action{Type: "end"}, func(p *game.Party) (*game.Seat, error) {
			if s := p.Acting(); s != nil {
				return s, nil
			}
			return nil, fail(400, "Nobody to skip.")
		})
	})
	api("POST games/{code}/leave", func(_ http.ResponseWriter, r *http.Request, u user, _ func(any) error) (any, error) {
		room, err := member(r, u)
		if err != nil {
			return nil, err
		}
		room.mu.Lock()
		defer room.mu.Unlock()
		p, seat, err := room.take(u.ID)
		if err != nil {
			return nil, err
		}
		g := room.game
		if len(g.Everyone()) == 1 {
			p.Busy = false
			if err := a.store.exec("DELETE FROM games WHERE code=?", g.Code); err != nil {
				return nil, err
			}
			g.Parties = nil
			room.publish()
			a.mu.Lock()
			delete(a.rooms, g.Code)
			a.mu.Unlock()
			return empty{}, nil
		}
		defer room.publish()
		playing := g.Status == "playing"
		p.Leave(seat)
		p.Finish()
		return empty{}, a.store.saveGame(g, playing)
	})

	/* ---------- files ---------- */
	mux.Handle("GET /", http.FileServerFS(static))

	version := strconv.Quote(strconv.FormatInt(time.Now().Unix(), 36))
	return http.NewCrossOriginProtection().Handler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "same-origin")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Cache-Control", "no-cache")
		if !strings.HasPrefix(r.URL.Path, "/api/") {
			h.Set("ETag", version) // embedded files only change with a new build
		}
		mux.ServeHTTP(w, r)
	}))
}
