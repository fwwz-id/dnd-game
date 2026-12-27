package game

import (
	"context"
	"encoding/json/v2"
	"slices"
	"strings"
	"testing"
)

func three(t *testing.T) (g *Party, a, b, c *Seat) {
	g = newGame("English", 0, hero(t, "elf", "ranger", "criminal", 0), hero(t, "dwarf", "fighter", "soldier", 0), hero(t, "human", "cleric", "acolyte", 0))
	for i, name := range []string{"Wren", "Borin", "Nyx"} {
		g.Seats[i].Hero.Name = name
	}
	return g, g.Seats[0], g.Seats[1], g.Seats[2]
}

func tell(text string) Narrate {
	return func(_ context.Context, _, _ string, _ []Tool, tell func(string, bool)) error {
		tell(text+"\nOPTIONS: a | b", true)
		return nil
	}
}

// do plays an action for a seat in whichever party it is, on its turn.
func do(t *testing.T, g *Game, s *Seat, act Action, narrate Narrate) *Party {
	t.Helper()
	p, _, err := g.Find(s.ID)
	if err != nil {
		t.Fatal(err)
	}
	p.Next, p.Busy = s.ID, true
	if err := play(p, s, act, narrate); err != nil {
		t.Fatalf("%+v: %v", act, err)
	}
	p.Finish()
	p, _, _ = g.Find(s.ID)
	return p
}

func TestSplitAndMeetAgain(t *testing.T) {
	p, wren, borin, nyx := three(t)
	g := p.Game
	do(t, g, wren, Action{Type: "move", Place: "road"}, tell("All on the road."))
	alone := do(t, g, wren, Action{Type: "move", Place: "quarry", Alone: true}, tell("Bones crunch under Wren."))
	pair, _, _ := g.Find(borin.ID)
	if len(g.Parties) != 2 || alone.Place != "quarry" || pair.Place != "road" || len(pair.Seats) != 2 || alone.At != morning+90+180 || pair.At != morning+90 {
		t.Fatalf("%+v %+v", alone, pair)
	}
	do(t, g, borin, Action{Type: "say", Text: "I search the cart"}, tell("The cart is empty."))

	hers, his := string(alone.View(wren.ID)), string(pair.View(borin.ID))
	if !strings.Contains(hers, "Bones crunch") || strings.Contains(hers, "cart is empty") || !strings.Contains(hers, "All on the road") {
		t.Error("Wren should read only her own story")
	}
	if !strings.Contains(his, "cart is empty") || strings.Contains(his, "Bones crunch") || strings.Contains(his, `"hp":`+"0") {
		t.Error("Borin should read only his own story")
	}
	var v struct {
		Seats  []struct{ ID string }
		Groups []struct {
			Heroes []struct{ Name string }
			Place  string
			Away   int
		}
	}
	if err := json.Unmarshal([]byte(his), &v, json.MatchCaseInsensitiveNames(true)); err != nil || len(v.Seats) != 2 || len(v.Groups) != 2 || v.Groups[1].Heroes[0].Name != "Wren" || v.Groups[1].Place != "quarry" || v.Groups[1].Away != 180 {
		t.Errorf("%v %+v", err, v)
	}

	// The narrator of one party knows about the other, and that its own heroes do not.
	prompt := pair.userPrompt("")
	if story, elsewhere, _ := strings.Cut(prompt, "<elsewhere>"); strings.Contains(story, "Bones crunch") || !strings.Contains(elsewhere, "Wren: at The Old Quarry") || !strings.Contains(elsewhere, "Bones crunch") {
		t.Error(prompt)
	}

	pair = do(t, g, borin, Action{Type: "move", Place: "quarry"}, tell("Together."))
	if len(g.Parties) != 1 || len(pair.Seats) != 3 || pair.At != morning+90+180 {
		t.Fatalf("they did not meet: %+v", pair)
	}
	if view := string(pair.View(wren.ID)); strings.Contains(view, "cart is empty") || !strings.Contains(view, "Together.") {
		t.Error("after meeting, each keeps their own past and shares the rest")
	}
	if prompt := pair.userPrompt(""); !strings.Contains(prompt, "The cart is empty. (only Borin and Nyx was there") || strings.Contains(prompt, "<elsewhere>") {
		t.Error(prompt)
	}
	_ = nyx
}

func TestAnyoneCanPlayOnAlone(t *testing.T) {
	p, wren, borin, nyx := three(t)
	borin.Dead, nyx.Dead, borin.HP, nyx.HP = true, true, 0, 0
	if p := do(t, p.Game, wren, Action{Type: "move", Place: "road", Alone: true}, nil); len(p.Parties) != 1 || len(p.Seats) != 3 {
		t.Error("heroes who are out of the adventure should not be left by themselves")
	}
}

func TestNarratorSplitsTheParty(t *testing.T) {
	p, wren, borin, nyx := three(t)
	try := func(input string) (string, error) {
		for _, tool := range p.tools(wren) {
			if tool.Name == "move_party" {
				return tool.Run([]byte(input))
			}
		}
		return "", nil
	}
	if _, err := try(`{"place":"road","heroes":"` + borin.ID + `"}`); err == nil || len(p.Parties) != 1 {
		t.Error("a player can send a friend away")
	}
	if _, err := try(`{"place":"road","heroes":"p0, Nyx"}`); err != nil || len(p.Parties) != 2 || len(p.Seats) != 2 || p.Seats[1] != nyx || p.Place != "road" {
		t.Errorf("%v %+v", err, p)
	}
}

func TestArrivingInAFight(t *testing.T) {
	p, wren, borin, _ := three(t)
	g := p.Game
	do(t, g, wren, Action{Type: "move", Place: "road", Alone: true}, tell("Alone."))
	alone, _, _ := g.Find(wren.ID)
	wren.HP = 500
	alone.startFight([]Group{{Monster: "ogre", Count: 1}})
	alone.Combat.Foes[0].HP = 5000
	all := do(t, g, borin, Action{Type: "move", Place: "road"}, tell("Here we come."))
	if len(g.Parties) != 1 || all.Combat == nil || len(all.Combat.Order) != 4 || all.Combat.Turn.ID != wren.ID {
		t.Fatalf("%+v", all)
	}
	if sq, ok := all.Combat.Spots[borin.ID]; !ok || sq == all.Combat.Spots[wren.ID] {
		t.Errorf("Borin has no square of his own: %v", all.Combat.Spots)
	}
	for _, s := range all.Seats {
		s.HP = 500
	}
	do(t, g, wren, Action{Type: "end"}, tell("Next."))
	if all.Combat.Turn.ID != borin.ID {
		t.Errorf("Borin should act in the first round: %+v", all.Combat)
	}
}

func TestMeetingWaitsForTheNarrator(t *testing.T) {
	p, wren, borin, _ := three(t)
	g := p.Game
	do(t, g, wren, Action{Type: "move", Place: "road", Alone: true}, tell("Alone."))
	alone, _, _ := g.Find(wren.ID)
	alone.Busy = true // Wren's narrator is still writing
	do(t, g, borin, Action{Type: "move", Place: "road"}, tell("There she is."))
	if len(g.Parties) != 2 {
		t.Fatal("a party was changed while its narrator wrote")
	}
	alone.Finish()
	if len(g.Parties) != 1 || len(alone.Seats) != 3 || !strings.Contains(g.Log[len(g.Log)-1].Text, "together again") {
		t.Errorf("%+v", g.Parties)
	}
}

func TestDistanceAndCamp(t *testing.T) {
	g := newGame("English", 3, hero(t, "dwarf", "fighter", "soldier", 900)) // the mountains
	s := g.Seats[0]
	for _, place := range []string{"pass", "bridge"} {
		do(t, g.Game, s, Action{Type: "move", Place: place}, tell("On."))
	}
	if g.Walked != 210+180 || g.Camp != nil {
		t.Fatalf("walked %d, camp %+v", g.Walked, g.Camp)
	}
	s.HP = 1
	do(t, g.Game, s, Action{Type: "move", Place: "lair"}, tell("Too far."))
	if g.Camp == nil || *g.Camp != (Camp{From: "bridge", To: "lair", Left: 60, Gone: 90}) || g.At != morning+dayWalk || g.PlaceName() != "Camp near Frostfang’s Hall" {
		t.Fatalf("%+v at %d, %s", g.Camp, g.At, g.PlaceName())
	}
	view := string(g.View("p0"))
	if !strings.Contains(view, `"place":"camp"`) || !strings.Contains(view, `"scene":"camp"`) || slices.Contains(g.Seen, "lair") {
		t.Error(view)
	}
	if err := play(g, s, Action{Type: "move", Place: "lair"}, nil); err == nil {
		t.Error("nobody can walk more than eight hours a day")
	}
	g.Rests.Long = 2 // tired heroes can always sleep
	do(t, g.Game, s, Action{Type: "rest", Kind: "long"}, tell("Zzz."))
	if g.At != 1440+dawn || g.Walked != 0 || s.HP < 20 {
		t.Errorf("woke at %s with %d HP", g.clock(g.At), s.HP)
	}
	do(t, g.Game, s, Action{Type: "move", Place: "lair"}, tell("There."))
	if g.Place != "lair" || g.Camp != nil || g.At != 1440+dawn+60 {
		t.Errorf("%s at %s", g.Place, g.clock(g.At))
	}
	for at, want := range map[int]int{12 * 60: 1440 + dawn, 21 * 60: 1440 + dawn, 26 * 60: 1440 + 10*60} {
		if wake(at) != want {
			t.Errorf("asleep at %d, awake at %d", at, wake(at))
		}
	}
}

func TestClocksStayClose(t *testing.T) {
	p, wren, borin, nyx := three(t)
	g := p.Game
	do(t, g, wren, Action{Type: "move", Place: "road", Alone: true}, tell("Go."))
	alone := do(t, g, wren, Action{Type: "rest", Kind: "long"}, tell("Zzz."))
	if err := play(alone, wren, Action{Type: "move", Place: "quarry"}, nil); err != errAhead {
		t.Errorf("got %v", err)
	}
	pair, _, _ := g.Find(borin.ID)
	nyx.HP, pair.Busy = 1, true
	if err := play(alone, wren, Action{Type: "catchup"}, nil); err == nil {
		t.Error("time jumped while the others were in the middle of something")
	}
	pair.Busy = false
	do(t, g, wren, Action{Type: "catchup"}, nil)
	if pair.At != alone.At || nyx.HP == 1 {
		t.Errorf("%s and %s, %d HP", g.clock(pair.At), g.clock(alone.At), nyx.HP)
	}
	do(t, g, wren, Action{Type: "move", Place: "quarry"}, tell("Go on."))
}

func TestFinishAndLeaveWhileApart(t *testing.T) {
	p, wren, borin, nyx := three(t)
	g := p.Game
	do(t, g, wren, Action{Type: "move", Place: "road", Alone: true}, tell("Go."))
	alone, _, _ := g.Find(wren.ID)
	alone.Leave(wren)
	if len(g.Parties) != 1 || len(g.Everyone()) != 2 {
		t.Fatalf("%+v", g.Parties)
	}
	do(t, g, borin, Action{Type: "move", Place: "road", Alone: true}, tell("Go."))
	p, _, _ = g.Find(borin.ID)
	p.finish(true, "Done.")
	if g.Status != "won" || borin.Hero.Victories != 1 || nyx.Hero.Victories != 1 {
		t.Error("everyone should win, wherever they are")
	}
}

func TestGamesFromBeforeSplittingLoad(t *testing.T) {
	old := `{"code":"OLD","adventure":{"places":[{"id":"a","name":"A","x":10,"y":10,"links":["b"]},{"id":"b","name":"B","x":50,"y":40,"links":["a"]}]},"lang":"English","status":"playing","place":"b","seen":["a","b"],"stuck":true,"rests":{"short":1,"long":2},"log":[{"id":1,"t":"narration","text":"Long ago."}],"seats":[{"id":"p0","hero":{"name":"Wren","species":"elf","cls":"ranger","level":1},"hp":3}]}`
	var g Game
	if err := json.Unmarshal([]byte(old), &g); err != nil {
		t.Fatal(err)
	}
	if err := g.Loaded([]byte(old)); err != nil {
		t.Fatal(err)
	}
	p := g.Parties[0]
	if p.Place != "b" || p.At != morning || !p.Stuck || p.Rests.Long != 2 || p.Seats[0].HP != 3 || p.minutes("a") != 150 || !strings.Contains(string(p.View("p0")), "Long ago.") {
		t.Errorf("%+v", p)
	}
}

func TestFightsFromBeforeTheBoardLoad(t *testing.T) {
	p, wren, _, _ := three(t)
	p.startFight([]Group{{Monster: "ogre", Count: 1}})
	for i, o := range p.Combat.Order {
		if o.ID == wren.ID {
			p.Combat.At, p.Combat.Turn = i, &Turn{ID: wren.ID, Action: 1}
		}
	}
	p.Combat.Map, p.Combat.Spots = nil, nil
	if err := p.Game.Loaded(nil); err != nil || len(p.Combat.Spots) != 4 || p.Combat.Turn.Steps != 6 {
		t.Errorf("%v %+v", err, p.Combat)
	}
}
