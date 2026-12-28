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
