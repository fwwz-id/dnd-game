package game

import (
	"context"
	"encoding/json/v2"
	"slices"
	"strings"
	"testing"
)

func kit(s *Seat, name string) Kit {
	for _, k := range s.Sheet().Kit {
		if k.Name == name {
			return k
		}
	}
	return Kit{}
}

func TestChangingGear(t *testing.T) {
	g := newGame("English", 0, hero(t, "human", "cleric", "soldier", 0), hero(t, "human", "wizard", "sage", 0))
	s, w := g.Seats[0], g.Seats[1]
	s.Hero.Picks = map[string][]string{"order": {"thaumaturge"}}
	equip := func(x *Seat, name string) {
		t.Helper()
		if _, _, err := g.heroAct(x, Action{Type: "equip", Item: name}); err != nil {
			t.Fatal(err)
		}
	}
	dex, all := s.Sheet().Mods["dex"], s.Sheet().AC
	if equip(s, "Shield"); s.Sheet().AC != all-2 {
		t.Errorf("AC %d without the shield, %d with it", s.Sheet().AC, all)
	}
	if equip(s, "Chain shirt"); s.Sheet().AC != 10+dex {
		t.Errorf("AC %d without anything", s.Sheet().AC)
	}
	s.Hero.receive("chain mail", "")
	if err := g.equip(s, "Chain mail"); err == nil || kit(s, "Chain mail").Off == "" {
		t.Error("a cleric wears heavy armor")
	}
	s.Hero.receive("leather armor", "")
	equip(s, "Chain shirt")
	equip(s, "Leather armor")
	if s.Sheet().AC != 11+dex || kit(s, "Chain shirt").On {
		t.Error("two suits of armor at once")
	}
	if err := g.equip(s, "Excalibur"); err != errNotOwned {
		t.Error(err)
	}

	// Two hands or a shield, and no bonus for untrained hands.
	s.Hero.receive("Oma’s bow", "longbow")
	equip(s, "Oma’s bow")
	sh := s.Sheet()
	if a := sh.Attacks[0]; a.Name != "Oma’s bow" || a.Hit != dex || a.Mastery != "" || !kit(s, "Oma’s bow").On || sh.melee().ID != "mace" {
		t.Errorf("%+v", a)
	}
	if equip(s, "Shield"); s.Sheet().Attacks[0].ID != "mace" || kit(s, "Oma’s bow").Off == "" {
		t.Error("a bow and a shield at once")
	}

	w.Effects.add(Effect{ID: "magearmor"})
	if ac := w.Sheet().AC; ac != 13+w.Sheet().Mods["dex"] {
		t.Errorf("mage armor: AC %d", ac)
	}
	w.Hero.Gear = []Gear{}
	if a := w.Sheet().Attacks; len(a) != 1 || a[0].ID != "unarmed" {
		t.Errorf("empty hands: %+v", a)
	}
}

func TestHeavyThings(t *testing.T) {
	s := NewSeat(hero(t, "human", "fighter", "soldier", 0), "p0", "P")
	fast := s.Sheet()
	s.Hero.Base["str"], s.Hero.Bonus["str"] = 8, 0
	if slow := s.Sheet(); slow.Speed != fast.Speed-2 || !slow.Attacks[0].unwieldy || fast.Attacks[0].unwieldy || !fast.noisy {
		t.Errorf("speed %d and %d", fast.Speed, slow.Speed)
	}
}

func TestMonksKeepTheirFists(t *testing.T) {
	s := NewSeat(hero(t, "human", "monk", "soldier", 0), "p0", "P")
	if a := s.Sheet().Attacks; a[0].ID != "unarmed" || a[1].Dmg != "1d8" || a[2].Dmg != "1d6" {
		t.Errorf("%+v", a)
	}
	if _, _, err := s.Hero.remove("Unarmed strike"); err == nil {
		t.Error("a monk gave their fists away")
	}
}

func TestGiving(t *testing.T) {
	g := newGame(Indonesian, 0, hero(t, "human", "rogue", "criminal", 0), hero(t, "human", "wizard", "sage", 0))
	a, b := g.Seats[0], g.Seats[1]
	b.Hero.Gold, a.Hero.Gold = 0, 10
	give := func(from *Seat, act Action) error {
		act.Type = "give"
		_, _, err := g.heroAct(from, act)
		return err
	}
	for _, act := range []Action{{Kind: "gold", Amount: 4, Target: b.ID}, {Kind: "potion", Target: b.ID}, {Item: "Shortbow", Target: b.ID}, {Item: "Thieves’ tools", Target: b.ID}, {Item: "Leather armor", Target: b.ID}} {
		if err := give(a, act); err != nil {
			t.Errorf("%+v: %v", act, err)
		}
	}
	if a.Hero.Gold != 6 || b.Hero.Gold != 4 || a.Hero.Potions != 1 || b.Hero.Potions != 3 || len(a.Hero.Items) != 0 || len(b.Hero.Items) != 2 || kit(b, "Leather armor").On || kit(b, "Shortbow").ID != "shortbow" || len(a.Sheet().Attacks) != 2 {
		t.Errorf("%+v\n%+v", a.Hero, b.Hero)
	}
	for _, act := range []Action{{Kind: "gold", Amount: 7, Target: b.ID}, {Kind: "gold", Amount: -5, Target: b.ID}, {Item: "Shortbow", Target: b.ID}, {Kind: "potion", Target: a.ID}, {Kind: "potion", Target: "nobody"}} {
		if give(a, act) == nil {
			t.Errorf("%+v went through", act)
		}
	}
	for !b.Hero.full() {
		b.Hero.receive("pebble", "")
	}
	if give(a, Action{Item: "Dagger", Target: b.ID}) == nil {
		t.Error("a full pack took more")
	}
	if last := g.Log[len(g.Log)-1]; last.With == "" || !strings.Contains(last.Text, last.With) {
		t.Errorf("%+v", last)
	}

	// Friends who are elsewhere cannot be reached.
	g.split([]*Seat{b})
	if give(a, Action{Kind: "potion", Target: b.ID}) == nil {
		t.Error("gave a potion to someone who is not here")
	}
}

func TestPacksInAFight(t *testing.T) {
	g, _ := arena(t, "ogre", at(0, 0), []int{at(3, 7), at(4, 7), at(7, 7)}, hero(t, "human", "cleric", "soldier", 0), hero(t, "human", "rogue", "criminal", 0), hero(t, "human", "rogue", "criminal", 0))
	s, near, far, turn := g.Seats[0], g.Seats[1], g.Seats[2], g.Combat.Turn
	do := func(act Action) error { _, _, err := g.heroAct(s, act); return err }
	if do(Action{Type: "give", Kind: "potion", Target: far.ID}) == nil {
		t.Error("handed a potion across the board")
	}
	if do(Action{Type: "equip", Item: "Chain shirt"}) == nil || do(Action{Type: "give", Item: "Chain shirt", Target: near.ID}) == nil {
		t.Error("took armor off in the middle of a fight")
	}
	give := Action{Type: "give", Kind: "potion", Target: near.ID}
	if err := do(give); err != nil || turn.Action != 1 {
		t.Errorf("the first thing is free: %v", err)
	}
	if err := do(give); err != nil || turn.Action != 0 {
		t.Errorf("the second takes an action: %v", err)
	}
	if do(Action{Type: "equip", Item: "Shield"}) == nil || do(Action{Type: "give", Kind: "gold", Amount: 1, Target: near.ID}) == nil {
		t.Error("did more than a turn allows")
	}
	turn.Action = 1
	if err := do(Action{Type: "equip", Item: "Shield"}); err != nil || turn.Action != 0 || kit(s, "Shield").On {
		t.Errorf("putting a shield away takes an action: %v", err)
	}
}

func TestUsingSkillsAndThings(t *testing.T) {
	g := newGame("English", 0, hero(t, "human", "rogue", "criminal", 0))
	s, prompt := g.Seats[0], ""
	narrate := func(use string, input string) Narrate {
		return func(_ context.Context, _, p string, tools []Tool, tell func(string, bool)) error {
			prompt = p
			if use != "" {
				i := slices.IndexFunc(tools, func(t Tool) bool { return t.Name == use })
				if _, err := tools[i].Run([]byte(input)); err != nil {
					t.Error(err)
				}
			}
			tell("Fine.\nOPTIONS: a | b", true)
			return nil
		}
	}
	if err := play(g, s, Action{Type: "say", Skill: "stealth", Text: "past the guard"}, narrate("", "")); err != nil || !strings.Contains(prompt, `skill "stealth"`) {
		t.Errorf("%v: %s", err, prompt)
	}
	if err := play(g, s, Action{Type: "say", Item: "Thieves’ tools"}, narrate("take_item", `{"hero":"p0","item":"thieves’ tools"}`)); err != nil || len(s.Hero.Items) != 0 || !strings.Contains(prompt, "using Stealth") {
		t.Errorf("%v: %v", err, s.Hero.Items)
	}
	for _, act := range []Action{{Skill: "juggling"}, {Item: "Thieves’ tools"}, {}} {
		if act.Type = "say"; play(g, s, act, narrate("", "")) == nil {
			t.Errorf("%+v went through", act)
		}
	}
	if err := play(g, s, Action{Type: "say", Text: "hi"}, narrate("give_item", `{"hero":"p0","item":"Moonbite","gear":"dagger"}`)); err != nil || kit(s, "Moonbite").ID != "dagger" {
		t.Errorf("%v: %+v", err, s.Hero.Gear)
	}
	if err := play(g, s, Action{Type: "say", Text: "hi"}, narrate("give_item", `{"hero":"p0","item":"shield","gear":"none"}`)); err != nil || kit(s, "Shield").Off == "" {
		t.Errorf("%v: %+v", err, s.Hero.Gear)
	}

	// In a fight, sneaking is the Hide action, and a spent action stays spent.
	g, _ = arena(t, "ogre", at(0, 0), []int{at(3, 7)}, hero(t, "human", "rogue", "criminal", 0))
	s = g.Seats[0]
	if err := play(g, s, Action{Type: "say", Skill: "stealth"}, nil); err == nil || !strings.Contains(err.Error(), "can see you") {
		t.Error(err)
	}
	g.Combat.Turn.Action = 0
	if play(g, s, Action{Type: "say", Skill: "athletics", Text: "push it"}, nil) == nil {
		t.Error("used a skill without an action")
	}
}

func TestHeroesFromBeforeGearLoad(t *testing.T) {
	g := newGame("English", 0, hero(t, "human", "cleric", "soldier", 0))
	saved, _ := json.Marshal(g.Game)
	i, j := strings.Index(string(saved), `"gear":[`), 0
	j = i + strings.Index(string(saved[i:]), "],") + 2
	old := append(slices.Clone(saved[:i]), saved[j:]...)
	var back Game
	if err := json.Unmarshal(old, &back); err != nil {
		t.Fatal(err)
	}
	if err := back.Loaded(old); err != nil || back.Everyone()[0].Sheet().AC != g.Seats[0].Sheet().AC || len(back.Everyone()[0].Hero.Gear) != 3 {
		t.Errorf("%v: %+v", err, back.Everyone()[0].Hero.Gear)
	}
}

func TestShop(t *testing.T) {
	g := newGame("English", 0, hero(t, "human", "fighter", "soldier", 0))
	s := g.Seats[0]
	h := s.Hero
	h.Gold = 20
	if w := g.wares(h); len(w) < 45 || w[0].Off != "" || w[0].Price < 1 {
		t.Fatalf("for sale: %v", w)
	}
	for _, act := range []Action{{Type: "buy", Item: "plate"}, {Type: "buy", Item: "unarmed"}, {Type: "buy", Item: "potion"}, {Type: "sell", Item: "Crown"}, {Type: "sell", Item: "Unarmed strike"}} {
		if play(g, s, act, nil) == nil {
			t.Errorf("%+v worked", act)
		}
	}
	if err := play(g, s, Action{Type: "buy", Item: "glaive"}, nil); err != nil || h.Gold != 0 || h.gear("Glaive", false) < 0 {
		t.Errorf("a glaive: %v, %d gold", err, h.Gold)
	}
	if err := play(g, s, Action{Type: "sell", Item: "Glaive"}, nil); err != nil || h.Gold != 10 || h.gear("Glaive", false) >= 0 {
		t.Errorf("sold: %v, %d gold", err, h.Gold)
	}
	g.Place = g.Adventure.Places[1].ID
	if play(g, s, Action{Type: "buy", Item: "club"}, nil) == nil || g.wares(h) != nil {
		t.Error("a shop in the wild")
	}
}

func TestNewGear(t *testing.T) {
	h := hero(t, "human", "fighter", "soldier", 6500)
	h.Gear = []Gear{{ID: "halberd", Name: "Halberd"}, {ID: "heavycrossbow", Name: "Heavy crossbow"}, {ID: "splint", Name: "Splint armor", On: true}}
	g, f := arena(t, "ogre", at(4, 4), []int{at(4, 6)}, h)
	s := g.Seats[0]
	if sh := s.Sheet(); sh.AC < 17 || sh.Attacks[0].Range != 2 || !sh.noisy {
		t.Errorf("%+v", sh)
	}
	if a, err := g.aim(s, f, s.Sheet().Attacks[0]); err != nil || a.Adv != 0 {
		t.Errorf("two squares away with a halberd: %+v, %v", a, err)
	}
	if err := g.attack(s, Action{Weapon: "heavycrossbow"}); err != nil {
		t.Fatal(err)
	}
	if g.attack(s, Action{Weapon: "heavycrossbow"}) == nil {
		t.Error("loaded twice in one action")
	}
	g.Combat.Turn = &Turn{ID: s.ID, Action: 1}
	if err := g.attack(s, Action{Weapon: "heavycrossbow"}); err != nil {
		t.Error(err)
	}
}

func TestGrips(t *testing.T) {
	g, f := arena(t, "ogre", at(4, 5), []int{at(4, 6), at(3, 5)}, hero(t, "human", "fighter", "soldier", 2700), hero(t, "human", "rogue", "soldier", 0))
	s := g.Seats[0]
	grip := func(how, effect string) {
		t.Helper()
		for range 200 {
			if f.Effects.has(effect) {
				return
			}
			g.Combat.Turn = &Turn{ID: s.ID, Action: 1}
			if err := g.attack(s, Action{Weapon: how}); err != nil {
				t.Fatal(err)
			}
		}
		t.Fatalf("%s never works", how)
	}
	grip("trip", "prone")
	f.Effects = nil
	grip("grab", "grappled")
	if s.Hero.Choose("feat", []string{"grappler"}, false) != nil || !s.Hero.grappler() {
		t.Error("no feat")
	}
	if a, _ := g.aim(s, f, s.Sheet().fist); a.Adv != 1 {
		t.Error("a grappler gains nothing")
	}
	f.Effects[0].DC = 99
	spot := g.Combat.Spots[f.ID]
	if g.foeTurn(f); g.Combat.Spots[f.ID] != spot || !f.held(s) {
		t.Error("walks off in a grip")
	}
	g.Combat.Spots[s.ID] = at(0, 9)
	if g.foeTurn(f); f.held(s) {
		t.Error("held from across the board")
	}
}

func TestAbilityPoints(t *testing.T) {
	h := hero(t, "human", "wizard", "sage", 2700)
	was := NewSheet(h, nil).Scores
	if n := was["int"] - h.Base["int"] - h.Bonus["int"]; n != 2 {
		t.Errorf("+%d by itself", n)
	}
	if err := h.Choose("asi", []string{"con", "dex"}, false); err != nil {
		t.Fatal(err)
	}
	if s := NewSheet(h, nil).Scores; s["int"] != was["int"]-2 || s["con"] != was["con"]+1 || s["dex"] != was["dex"]+1 {
		t.Errorf("%v after %v", s, was)
	}
	// A hero from before there was a choice keeps their points.
	h = hero(t, "human", "wizard", "sage", 2700)
	h.ASI = map[string]int{"con": 2}
	if s := NewSheet(h, nil).Scores; s["con"] != h.Base["con"]+h.Bonus["con"]+2 {
		t.Errorf("%v", s)
	}
	for _, id := range []string{"initiate-cleric", "initiate-druid", "initiate-wizard"} {
		x := hero(t, "human", "fighter", "soldier", 0)
		x.Lineage = id
		if s := NewSeat(x, "x", "P"); len(s.Free) != 1 || len(s.Sheet().Cantrips) != 2 || s.Sheet().SpellHit < 1 {
			t.Errorf("%s: %v %v", id, s.Free, s.Sheet().Cantrips)
		}
	}
}

func TestStealing(t *testing.T) {
	g := newGame(Indonesian, 0, hero(t, "human", "rogue", "criminal", 0), hero(t, "human", "wizard", "sage", 0))
	thief, x := g.Seats[0], g.Seats[1]
	try := func(tool, input string) error {
		t.Helper()
		var err error
		if e := play(g, thief, Action{Type: "say", Text: "psst"}, func(_ context.Context, _, _ string, tools []Tool, tell func(string, bool)) error {
			run := tools[slices.IndexFunc(tools, func(t Tool) bool { return t.Name == tool })].Run
			if _, err = run([]byte(input)); err == nil && tool == "steal" {
				if _, again := run([]byte(input)); again == nil {
					t.Error("stole twice in one action")
				}
			}
			tell("Fine.\nOPTIONS: a | b", true)
			return nil
		}); e != nil {
			t.Fatal(e)
		}
		g.Next = thief.ID
		return err
	}
	last := func() string { return g.Log[len(g.Log)-2].Text } // before the story

	// Someone who is out cold notices nothing.
	x.HP, x.Hero.Items, x.Hero.Gold, x.Hero.Potions = 0, []string{"Ruby"}, 10, 1
	thief.Hero.Items, thief.Hero.Gold, thief.Hero.Potions = nil, 0, 0
	for _, in := range []string{`{"hero":"q","item":"ruby"}`, `{"hero":"q","gold":50}`, `{"hero":"q","item":"Healing potion"}`} {
		if err := try("steal", in); err != nil || !strings.Contains(last(), "nyolong") {
			t.Errorf("%s: %v, %s", in, err, last())
		}
	}
	if len(x.Hero.Items) != 0 || x.Hero.Gold != 0 || x.Hero.Potions != 0 || !slices.Equal(thief.Hero.Items, []string{"Ruby"}) || thief.Hero.Gold != 10 || thief.Hero.Potions != 1 {
		t.Errorf("%+v\n%+v", x.Hero, thief.Hero)
	}
	rolls := len(g.Log)
	for _, in := range []string{`{"hero":"q","item":"ruby"}`, `{"hero":"q","gold":5}`, `{"hero":"q"}`, `{"hero":"p0","item":"ruby"}`, `{"hero":"nobody","item":"ruby"}`} {
		if try("steal", in) == nil {
			t.Errorf("%s went through", in)
		}
	}
	for _, e := range g.Log[rolls:] {
		if e.T == "roll" {
			t.Error("rolled for something that cannot be stolen")
		}
	}

	// A caught thief gets nothing, and the friend is careful until they sleep.
	x.HP, x.Hero.Gold = 5, 10
	thief.Hero.Base["dex"] = 1
	for !x.Wary {
		x.Hero.Gold, thief.Hero.Gold = 10, 10
		if err := try("steal", `{"hero":"q","gold":5}`); err != nil || x.Wary != strings.Contains(last(), "mergokin") || x.Wary != (x.Hero.Gold == 10) || x.Hero.Gold+thief.Hero.Gold != 20 {
			t.Fatalf("%v: %d gold, %s", err, x.Hero.Gold, last())
		}
	}
	try("steal", `{"hero":"q","gold":5}`)
	if i := slices.IndexFunc(g.Log[len(g.Log)-4:], func(e *Entry) bool { return e.T == "roll" }); g.Log[len(g.Log)-4+i].Roll.DC != 15+x.Sheet().Skills["perception"] {
		t.Error("a wary friend is as easy to rob as before")
	}
	if x.restore(); x.Wary {
		t.Error("still wary after a night")
	}

	// Giving in words moves the thing too.
	if err := try("hand_over", `{"hero":"q","item":"Ruby"}`); err != nil || len(thief.Hero.Items) != 0 || !slices.Equal(x.Hero.Items, []string{"Ruby"}) {
		t.Errorf("%v: %v, %v", err, thief.Hero.Items, x.Hero.Items)
	}
	// Nobody can reach a friend who is elsewhere.
	g.split([]*Seat{x})
	if try("steal", `{"hero":"q","item":"Ruby"}`) == nil {
		t.Error("stole from someone who is not here")
	}
}

func TestWornThingsStay(t *testing.T) {
	g := newGame("English", 0, hero(t, "human", "rogue", "criminal", 0), hero(t, "human", "cleric", "soldier", 0))
	if err := g.steal(g.Seats[0], g.Seats[1], Action{Item: "Chain shirt"}); err == nil || len(g.Seats[0].Hero.Gear) != len(rules.Classes["rogue"].Weapons)+1 {
		t.Errorf("stole the shirt off their back: %v", err)
	}
}
