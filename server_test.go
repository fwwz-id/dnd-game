package main

import (
	"bufio"
	"bytes"
	"encoding/json/v2"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
	"time"
)

// fakeAI stands in for the AI service. It hands out replies in order, then repeats the last one.
type fakeAI struct {
	mu      sync.Mutex
	replies []string // stream events, or "!status body"
	asked   []string
	auth    string
	gate    chan struct{} // when set, answers wait for it
}

func text(s string) string {
	d, _ := json.Marshal(s)
	return `{"choices":[{"delta":{"content":` + string(d) + `}}]}`
}

func toolCall(name, input string) string {
	a, _ := json.Marshal(input[:3])
	b, _ := json.Marshal(input[3:])
	return `{"choices":[{"delta":{"content":null,"tool_calls":[{"index":0,"id":"a","function":{"name":"` + name + `","arguments":` + string(a) + `}}]}}]}` + "\n" +
		`{"choices":[{"finish_reason":"tool_calls","delta":{"tool_calls":[{"index":0,"function":{"arguments":` + string(b) + `}}]}}]}`
}

func (f *fakeAI) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	f.mu.Lock()
	f.asked, f.auth = append(f.asked, string(body)), r.Header.Get("Authorization")
	reply, gate := f.replies[0], f.gate
	if len(f.replies) > 1 {
		f.replies = f.replies[1:]
	}
	f.mu.Unlock()
	if gate != nil {
		<-gate
	}
	if status, body, ok := strings.Cut(reply, " "); ok && status[0] == '!' {
		var code int
		fmt.Sscan(status[1:], &code)
		w.WriteHeader(code)
		io.WriteString(w, body)
		return
	}
	for part := range strings.SplitSeq(reply, "\n") {
		fmt.Fprintf(w, "data: %s\n\n", part)
	}
	io.WriteString(w, `data: {"choices":[],"usage":{"prompt_tokens":10}}`+"\n\ndata: [DONE]\n\n")
}

func (f *fakeAI) say(replies ...string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.replies = replies
}

func (f *fakeAI) last() string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.asked[len(f.asked)-1]
}

func setup(t *testing.T) (*httptest.Server, *app, *fakeAI) {
	t.Parallel()
	ai := &fakeAI{replies: []string{text("Rain falls on the inn.\n\nOPTIONS: Look | Listen | Leave")}}
	service := httptest.NewServer(ai)
	t.Cleanup(service.Close)
	s, err := openStore(filepath.Join(t.TempDir(), "game.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.db.Close() })
	a := newApp(s, &narrator{url: service.URL + "/v1/", key: "k", model: "m"}, "mellon", 300)
	server := httptest.NewServer(a.routes(fstest.MapFS{"index.html": {Data: []byte("hi")}}))
	t.Cleanup(server.Close)
	t.Cleanup(a.turns.Wait)
	t.Cleanup(func() { close(a.closing) })
	return server, a, ai
}

type reply struct {
	status int
	body   []byte
}

func (r reply) into(t *testing.T, v any) {
	t.Helper()
	if err := json.Unmarshal(r.body, v); err != nil || r.status != 200 {
		t.Fatalf("%d %s: %v", r.status, r.body, err)
	}
}

type player struct {
	t    *testing.T
	url  string
	http *http.Client
}

func newPlayer(t *testing.T, server *httptest.Server) *player {
	jar, _ := cookiejar.New(nil)
	return &player{t, server.URL, &http.Client{Jar: jar}}
}

func (p *player) send(method, path, body string) reply {
	p.t.Helper()
	req, _ := http.NewRequest(method, p.url+"/api/"+path, strings.NewReader(body))
	res, err := p.http.Do(req)
	if err != nil {
		p.t.Fatal(err)
	}
	defer res.Body.Close()
	data, _ := io.ReadAll(res.Body)
	return reply{res.StatusCode, data}
}

func (p *player) want(status int, method, path, body string) reply {
	p.t.Helper()
	r := p.send(method, path, body)
	if r.status != status {
		p.t.Fatalf("%s %s: got %d %s, want %d", method, path, r.status, r.body, status)
	}
	return r
}

type gameView struct {
	Busy, Stuck bool
	Status      string
	Options     []string
	Turn        *struct{ ID string }
	Roll        *struct{ ID, Label string }
	Seats       []struct {
		ID   string
		Hero struct{ Name string }
	}
	Log []struct{ T, Text, Who, Label string }
}

// watch follows the live stream until the game looks right.
func (p *player) watch(code string, right func(gameView) bool) gameView {
	p.t.Helper()
	res, err := p.http.Get(p.url + "/api/games/" + code + "/stream")
	if err != nil {
		p.t.Fatal(err)
	}
	defer res.Body.Close()
	timeout := time.AfterFunc(5*time.Second, func() { res.Body.Close() })
	defer timeout.Stop()
	for in := bufio.NewReader(res.Body); ; {
		line, err := in.ReadString('\n')
		if err != nil {
			p.t.Fatalf("the game never looked right: %v", err)
		}
		if data, ok := strings.CutPrefix(line, "data: "); ok {
			var g gameView
			if json.Unmarshal([]byte(data), &g, json.MatchCaseInsensitiveNames(true)); right(g) {
				return g
			}
		}
	}
}

func settled(g gameView) bool { return g.Status != "" && !g.Busy }

const heroBody = `{"species":"dwarf","cls":"fighter","background":"soldier","name":"%s","level":5,"gold":9999,"step":6,"method":"array",
	"base":{"str":15,"con":14,"dex":13,"wis":12,"cha":10,"int":8},"bonus":{"str":2,"con":1,"dex":0},"skills":["perception","survival"],"cantrips":[],"spells":[]}`

func (p *player) join(name string) *player {
	p.t.Helper()
	p.want(200, "POST", "signup", `{"name":"`+name+`","password":"longenough","invite":"mellon"}`)
	return p
}

func (p *player) hero(name string) string {
	p.t.Helper()
	var h struct {
		ID    string `json:"id"`
		Level int    `json:"level"`
		Gold  int    `json:"gold"`
		Sheet struct {
			HPMax int `json:"hpMax"`
		} `json:"sheet"`
	}
	p.want(200, "POST", "heroes", fmt.Sprintf(heroBody, name)).into(p.t, &h)
	if h.Level != 1 || h.Gold > 100 || h.Sheet.HPMax != 13 {
		p.t.Fatalf("%+v", h)
	}
	return h.ID
}

func (p *player) start(hero string) string {
	p.t.Helper()
	var g struct {
		Code string `json:"code"`
	}
	p.want(200, "POST", "games", `{"heroId":"`+hero+`","adventureId":"mill","lang":"Bahasa Indonesia"}`).into(p.t, &g)
	return g.Code
}

func TestAccounts(t *testing.T) {
	server, _, _ := setup(t)
	ana, eve := newPlayer(t, server), newPlayer(t, server)
	ana.want(401, "GET", "heroes", "")
	ana.want(403, "POST", "signup", `{"name":"Ana","password":"longenough","invite":"no"}`)
	ana.want(400, "POST", "signup", `{"name":"Ana","password":"short","invite":"mellon"}`)
	ana.join("Ana")
	eve.want(409, "POST", "signup", `{"name":"ana","password":"longenough","invite":"mellon"}`)
	eve.want(401, "POST", "login", `{"name":"Ana","password":"wrong-one"}`)
	eve.want(401, "POST", "login", `{"name":"Nobody","password":"longenough"}`)
	eve.want(401, "GET", "heroes", "")
	eve.want(200, "POST", "login", `{"name":"ana","password":"longenough"}`)
	eve.want(200, "POST", "logout", "")
	eve.want(401, "GET", "heroes", "")
	ana.want(200, "GET", "heroes", "")

	req, _ := http.NewRequest("POST", server.URL+"/api/logout", nil)
	req.Header.Set("Sec-Fetch-Site", "cross-site")
	if res, err := ana.http.Do(req); err != nil || res.StatusCode != 403 {
		t.Errorf("another website can act for a player: %v %v", res, err)
	}
	for range 20 {
		eve.send("POST", "login", `{"name":"Ana","password":"guess-guess"}`)
	}
	eve.want(429, "POST", "login", `{"name":"Ana","password":"longenough"}`)
}

func TestSharedGame(t *testing.T) {
	server, _, ai := setup(t)
	ana, budi := newPlayer(t, server).join("Ana"), newPlayer(t, server).join("Budi")
	mira, sari := ana.hero("Mira"), budi.hero("Sari")
	budi.want(200, "DELETE", "heroes/"+mira, "")
	if n := bytes.Count(ana.want(200, "GET", "heroes", "").body, []byte(`"sheet"`)); n != 1 {
		t.Fatal("someone else can retire Ana's hero")
	}
	budi.want(400, "POST", "games", `{"heroId":"`+mira+`","adventureId":"mill"}`)

	code := ana.start(mira)
	g := ana.watch(code, settled)
	if g.Stuck || g.Log[len(g.Log)-1].Text != "Rain falls on the inn." || strings.Join(g.Options, " ") != "Look Listen Leave" {
		t.Fatalf("%+v", g)
	}
	if ai.auth != "Bearer k" || !strings.Contains(ai.last(), "Write all narration and options in Bahasa Indonesia") {
		t.Error("the narrator was not asked properly")
	}
	ana.want(400, "POST", "games", `{"heroId":"`+mira+`","adventureId":"mill"}`) // a hero can only be in one adventure

	budi.want(403, "GET", "games/"+code+"/stream", "")
	budi.want(403, "POST", "games/"+code+"/act", `{"type":"say","text":"hi"}`)
	budi.want(404, "POST", "games/AAAAA/join", `{"heroId":"`+sari+`"}`)
	budi.want(200, "POST", "games/"+strings.ToLower(code)+"/join", `{"heroId":"`+sari+`"}`)
	g = ana.watch(code, func(g gameView) bool { return settled(g) && len(g.Seats) == 2 })

	// Ana lets Budi go first. He acts, and she sees the roll and the story on her own phone.
	budi.want(400, "POST", "games/"+code+"/act", `{"type":"say","text":"me first"}`)
	asked := len(ai.asked)
	budi.want(200, "POST", "games/"+code+"/skip", "")
	if len(ai.asked) != asked {
		t.Error("skipping should not cost a narration")
	}
	ai.say(toolCall("ability_check", `{"hero":"`+g.Seats[1].ID+`","skill":"perception","dc":12,"why":"to look"}`), text("Something moves.\nOPTIONS: a | b | c"))
	seen := make(chan gameView)
	go func() {
		seen <- ana.watch(code, func(g gameView) bool { return settled(g) && g.Log[len(g.Log)-1].Text == "Something moves." })
	}()
	budi.want(200, "POST", "games/"+code+"/act", `{"type":"say","text":"I look around"}`)
	g = <-seen
	rolled := false
	for _, e := range g.Log {
		rolled = rolled || e.T == "roll" && e.Who == "Sari" && e.Label == "Perception"
	}
	if !rolled {
		t.Errorf("no roll: %+v", g.Log)
	}

	// While the narrator speaks, nobody else can act, and nothing breaks.
	gate := make(chan struct{})
	ai.mu.Lock()
	ai.gate = gate
	ai.mu.Unlock()
	acted := make(chan reply)
	go func() { acted <- ana.send("POST", "games/"+code+"/act", `{"type":"say","text":"I wait"}`) }()
	budi.watch(code, func(g gameView) bool { return g.Busy })
	budi.want(409, "POST", "games/"+code+"/act", `{"type":"say","text":"me too"}`)
	budi.want(409, "POST", "games/"+code+"/leave", "")
	close(gate)
	if r := <-acted; r.status != 200 {
		t.Errorf("%d %s", r.status, r.body)
	}

	ai.say(`!400 {"error":"secret Budget has been exceeded"}`)
	if r := budi.want(502, "POST", "games/"+code+"/act", `{"type":"say","text":"hello"}`); !strings.Contains(string(r.body), "out of credit") || strings.Contains(string(r.body), "secret") {
		t.Errorf("%s", r.body)
	}
	if g := ana.watch(code, settled); !g.Stuck {
		t.Error("nobody can ask the narrator again")
	}
	ana.want(200, "POST", "games/"+code+"/leave", "")
	if string(ana.want(200, "GET", "games", "").body) != "[]" || string(budi.want(200, "GET", "games", "").body) == "[]" {
		t.Error("only Ana should have left")
	}
	budi.want(200, "POST", "games/"+code+"/leave", "")
	ana.want(404, "POST", "games/"+code+"/join", `{"heroId":"`+mira+`"}`)
	ana.start(mira) // free again
}

func TestTapToRoll(t *testing.T) {
	server, a, ai := setup(t)
	ana := newPlayer(t, server).join("Ana")
	code := ana.start(ana.hero("Mira"))
	id := ana.watch(code, settled).Seats[0].ID
	act := "games/" + code + "/act"
	ana.want(400, "POST", act, `{"type":"roll"}`)
	ana.want(200, "POST", act, `{"type":"dice","manual":true}`)
	jump := func() chan reply {
		ai.say(toolCall("ability_check", `{"hero":"`+id+`","skill":"athletics","dc":12,"why":"to jump"}`), text("Done.\nOPTIONS: a | b | c"))
		acted := make(chan reply)
		go func() { acted <- ana.send("POST", act, `{"type":"say","text":"I jump"}`) }()
		return acted
	}
	acted := jump()
	g := ana.watch(code, func(g gameView) bool { return g.Roll != nil })
	if !g.Busy || g.Roll.ID != id || g.Roll.Label != "Athletics" || g.Log[len(g.Log)-1].T == "roll" {
		t.Errorf("%+v", g)
	}
	ana.want(200, "POST", act, `{"type":"roll"}`)
	ana.want(400, "POST", act, `{"type":"roll"}`)
	if r := <-acted; r.status != 200 {
		t.Errorf("%d %s", r.status, r.body)
	}
	if g = ana.watch(code, settled); g.Roll != nil || g.Log[len(g.Log)-2].T != "roll" {
		t.Errorf("%+v", g)
	}
	a.rollWait = time.Millisecond // nobody taps
	if r := <-jump(); r.status != 200 {
		t.Errorf("%d %s", r.status, r.body)
	}
	if g = ana.watch(code, settled); g.Log[len(g.Log)-2].T != "roll" {
		t.Errorf("%+v", g)
	}
}

func TestGamesSurviveARestart(t *testing.T) {
	server, a, _ := setup(t)
	ana := newPlayer(t, server).join("Ana")
	hero := ana.hero("Mira")
	code := ana.start(hero)
	ana.watch(code, settled)
	r, _ := a.room(code)
	r.game.Everyone()[0].Hero.Gold = 77
	ana.want(200, "POST", "games/"+code+"/act", `{"type":"say","text":"I count my coins"}`)

	again := newApp(a.store, a.ai, "mellon", 1)
	server.Config.Handler = again.routes(fstest.MapFS{})
	if g := ana.watch(code, settled); len(g.Log) != 3 {
		t.Errorf("%+v", g.Log)
	}
	if !bytes.Contains(ana.want(200, "GET", "heroes", "").body, []byte(`"gold":77`)) {
		t.Error("the hero's gold did not go back to the roster")
	}
	ana.want(200, "POST", "games/"+code+"/act", `{"type":"say","text":"one"}`)
	if r := ana.want(502, "POST", "games/"+code+"/act", `{"type":"say","text":"two"}`); !strings.Contains(string(r.body), "limit") {
		t.Errorf("the daily limit does nothing: %s", r.body)
	}
}

func TestNarratorService(t *testing.T) {
	server, a, ai := setup(t)
	ana := newPlayer(t, server).join("Ana")
	code := ana.start(ana.hero("Mira"))
	ana.watch(code, settled)
	ai.say(`!503 busy`, toolCall("nonsense", `{"a":1}`), toolCall("remember", `{oops}`),
		`{"choices":[{"delta":{"reasoning_content":"hmm"}}]}`+"\n"+text("<think>secret")+"\n"+text(" plan</think>Pintu “terbuka”")+"\n"+text("."))
	ana.want(200, "POST", "games/"+code+"/act", `{"type":"say","text":"I open the door"}`)
	if g := ana.watch(code, settled); g.Log[len(g.Log)-1].Text != "Pintu “terbuka”." {
		t.Errorf("%+v", g.Log[len(g.Log)-1])
	}
	if last := ai.last(); !strings.Contains(last, "Unknown tool.") || !strings.Contains(last, "not valid JSON") {
		t.Error("the narrator does not hear about its mistakes")
	}

	// Text before a roll stays, however long the text after it is.
	long := strings.Repeat("The gate opens. ", 20)
	n := len(ana.watch(code, settled).Log)
	ai.say(text("You lean on the gate.")+"\n"+toolCall("ability_check", `{"hero":"Mira","skill":"athletics","dc":10,"why":"push"}`), text(long)+"\n"+text("\n\nOPTIONS: a | b")+"\n"+toolCall("remember", `{"fact":"The gate is open."}`))
	ana.want(200, "POST", "games/"+code+"/act", `{"type":"say","text":"I push the gate"}`)
	if l := ana.watch(code, settled).Log[n:]; len(l) != 4 || l[1].Text != "You lean on the gate." || l[2].T != "roll" || l[3].Text != strings.TrimSpace(long) {
		t.Errorf("%+v", l)
	}

	place := func(id, link string) string {
		return `{"id":"` + id + `","name":"` + id + `","x":10,"y":20,"links":["` + link + `"],"desc":"d","foes":[]}`
	}
	ai.say(`!400 unknown reasoning_effort`, text("not a story"), text(`{"title":"Night market","intro":"i","places":[`+place("a", "b")+`,`+place("b", "c")+`,`+place("c", "a")+`]}`))
	ana.want(200, "POST", "adventures", `{"idea":"a haunted night market","level":2}`)
	if !bytes.Contains(ana.want(200, "GET", "adventures", "").body, []byte("Night market")) {
		t.Error("the new adventure is not on the list")
	}
	if a.ai.key == "" || bytes.Contains(ana.want(200, "GET", "me", "").body, []byte(a.ai.model+`"k`)) {
		t.Error("unexpected narrator details")
	}
}

func TestFiles(t *testing.T) {
	server, _, _ := setup(t)
	for path, want := range map[string]int{"/": 200, "/..%2fgo.mod": 404, "/api/nothing": 404} {
		res, err := http.Get(server.URL + path)
		if err != nil || res.StatusCode != want {
			t.Errorf("%s: %v %v", path, res.StatusCode, err)
		}
	}
}

func TestNewCode(t *testing.T) {
	for range 1000 {
		if c := newCode(); !regexp.MustCompile(`^[A-HJ-NP-Z2-7]{5}$`).MatchString(c) {
			t.Fatal(c)
		}
	}
}

func TestTwoPartiesPlayAtTheSameTime(t *testing.T) {
	server, _, ai := setup(t)
	ana, budi := newPlayer(t, server).join("Ana"), newPlayer(t, server).join("Budi")
	code := ana.start(ana.hero("Mira"))
	ana.watch(code, settled)
	budi.want(200, "POST", "games/"+code+"/join", `{"heroId":"`+budi.hero("Sari")+`"}`)
	ana.watch(code, func(g gameView) bool { return settled(g) && len(g.Seats) == 2 })
	act := "games/" + code + "/act"

	gate := make(chan struct{})
	setGate := func(c chan struct{}) {
		ai.mu.Lock()
		defer ai.mu.Unlock()
		ai.gate = c
	}
	setGate(gate)
	ai.say(text("Mira walks alone.\nOPTIONS: a | b"), text("Sari waits at the inn.\nOPTIONS: c | d"))
	moved := make(chan reply)
	asked := len(ai.asked)
	go func() { moved <- ana.send("POST", act, `{"type":"move","place":"road","alone":true}`) }()
	ana.watch(code, func(g gameView) bool { return g.Busy && len(g.Seats) == 1 })
	for { // until Ana's narrator has the question
		ai.mu.Lock()
		n := len(ai.asked)
		ai.mu.Unlock()
		if n > asked {
			break
		}
		time.Sleep(time.Millisecond)
	}
	setGate(nil)
	budi.want(200, "POST", act, `{"type":"say","text":"I order soup"}`)
	if g := budi.watch(code, settled); len(g.Seats) != 1 || g.Log[len(g.Log)-1].Text != "Sari waits at the inn." {
		t.Errorf("%+v", g)
	}
	close(gate)
	if r := <-moved; r.status != 200 {
		t.Fatalf("%d %s", r.status, r.body)
	}
	g := ana.watch(code, settled)
	if last := g.Log[len(g.Log)-1].Text; last != "Mira walks alone." {
		t.Errorf("Ana reads %q", last)
	}
	for _, e := range g.Log {
		if strings.Contains(e.Text, "soup") {
			t.Error("Ana reads Budi's story")
		}
	}
	budi.want(200, "POST", act, `{"type":"move","place":"road"}`)
	ana.watch(code, func(g gameView) bool { return settled(g) && len(g.Seats) == 2 })
	budi.want(200, "POST", "games/"+code+"/leave", "")
}

func TestChoosingPowers(t *testing.T) {
	server, _, _ := setup(t)
	ana, eve := newPlayer(t, server).join("Ana"), newPlayer(t, server).join("Eve")
	id := ana.hero("Mira")
	var h struct {
		Choices []struct {
			ID   string   `json:"id"`
			Got  []string `json:"got"`
			Open bool     `json:"open"`
		} `json:"choices"`
	}
	first := `{"id":"style","picks":["archery"]}`
	eve.want(400, "POST", "heroes/"+id+"/choose", first)
	ana.want(200, "POST", "heroes/"+id+"/choose", first).into(t, &h)
	if len(h.Choices) != 1 || h.Choices[0].Got[0] != "archery" || h.Choices[0].Open {
		t.Errorf("%+v", h)
	}
	if r := ana.want(200, "GET", "heroes", ""); !bytes.Contains(r.body, []byte(`"got":["archery"]`)) {
		t.Error("the choice is not saved")
	}
	ana.want(400, "POST", "heroes/"+id+"/choose", `{"id":"style","picks":["defense"]}`)
	ana.start(id)
	ana.want(400, "POST", "heroes/"+id+"/choose", first) // the game holds the hero now
}
