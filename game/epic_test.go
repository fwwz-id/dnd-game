package game

import (
	"slices"
	"testing"
)

// eventually repeats something that depends on dice.
func eventually(t *testing.T, what string, try func() bool) {
	t.Helper()
	for range 300 {
		if try() {
			return
		}
	}
	t.Errorf("never: %s", what)
}

func TestBarbarianToTwenty(t *testing.T) {
	g, s, f := level(t, "barbarian", 20, "ogre")
	if sh := s.Sheet(); sh.Scores["str"] < 24 || sh.Scores["con"] < 18 {
		t.Errorf("not a champion: %v", sh.Scores)
	}
	if s.might() < 24 {
		t.Error("no might")
	}
	use(t, g, s, "rage")
	eventually(t, "gets up in rage", func() bool {
		s.HP, s.Uses["defiant"] = 5, 0
		g.hurtHero(s, 50, "fire", "x")
		return s.HP == 40
	})
	s.HP = 500
	fresh(g, s)
	use(t, g, s, "reckless")
	use(t, g, s, "trick:stagger")
	use(t, g, s, "trick:sunder")
	if use(t, g, s, "trick:hamstring"); !slices.Equal(s.tricks(), []string{"sunder", "hamstring"}) {
		t.Errorf("tricks: %v", s.tricks())
	}
	eventually(t, "a sundering hit", func() bool {
		fresh(g, s)
		g.strike(s, f, s.Sheet().Attacks[0])
		return f.Effects.has("sundered") && f.Effects.has("slowed")
	})
	eventually(t, "a scared foe", func() bool {
		s.Uses["presence"] = 1
		fresh(g, s)
		use(t, g, s, "presence")
		return f.Effects.has("scared")
	})
	was := g.Combat.Spots[f.ID]
	if g.foeTurn(f); g.Combat.Spots[f.ID] != was {
		t.Error("a scared foe walks")
	}
}

func TestFighterToTwenty(t *testing.T) {
	g, s, f := level(t, "fighter", 20, "ogre")
	if n := s.Sheet().AttacksPerTurn; n != 4 {
		t.Errorf("%d attacks", n)
	}
	eventually(t, "studies a foe", func() bool { f.Effects = nil; g.strike(s, f, s.Sheet().Attacks[0]); return f.Effects.has("vexed") })
	s.HP = 60
	for range 2 {
		g.endTurn()
	}
	if !told(g, "Survivor") {
		t.Error("no survivor")
	}
}

func TestMonkToTwenty(t *testing.T) {
	g, s, f := level(t, "monk", 20, "ogre")
	if s.Sheet().Scores["dex"] < 24 {
		t.Error("body and mind")
	}
	use(t, g, s, "superior")
	if hp := s.HP; g.hurtHero(s, 20, "fire", "x") != 10 || s.HP != hp-10 {
		t.Error("no superior defense")
	}
	use(t, g, s, "patient")
	steps := g.Combat.Turn.Steps
	if use(t, g, s, "fleet"); g.Combat.Turn.Steps <= steps {
		t.Error("not fleet")
	}
	eventually(t, "vibrates", func() bool {
		s.Uses["focus"] = 9
		fresh(g, s)
		if !slices.Contains(s.tricks(), "palm") {
			use(t, g, s, "trick:palm")
		}
		g.strike(s, f, s.Sheet().fist)
		return f.Effects.has("quivering")
	})
	f.HP = 5000
	fresh(g, s)
	if use(t, g, s, "quiver"); f.HP > 4995 || f.Effects.has("quivering") {
		t.Errorf("%d HP", f.HP)
	}
}

func TestRogueToTwenty(t *testing.T) {
	g, s, f := level(t, "rogue", 20, "ogre")
	turns := 0
	for _, o := range g.Combat.Order {
		if o.ID == s.ID {
			turns++
		}
	}
	if turns != 2 {
		t.Errorf("%d turns in round one", turns)
	}
	for g.Combat.Round < 2 && g.Combat != nil {
		s.HP = 500
		g.endTurn()
	}
	if len(g.Combat.Order) != 2 {
		t.Errorf("order: %v", g.Combat.Order)
	}
	eventually(t, "knocks out", func() bool {
		s.HP, f.HP = 500, 500
		fresh(g, s)
		s.Effects = Effects{{ID: "hidden"}, {ID: "trick", Src: "knockout"}, {ID: "trick", Src: "obscure"}}
		g.Combat.Spots[f.ID] = at(4, 7)
		g.Combat.Spots[s.ID] = at(4, 8)
		g.strike(s, f, s.Sheet().Attacks[0])
		return f.Effects.has("asleep")
	})
	s.Uses["stroke"] = 1
	r := &Roll{Pick: 3, Total: 5, DC: 20, Bonus: 2}
	if s.luck(r); r.Total != 22 || s.Uses["stroke"] != 0 {
		t.Errorf("%+v", r)
	}
}

func TestPaladinToTwenty(t *testing.T) {
	g, s, f := level(t, "paladin", 20, "ogre")
	use(t, g, s, "nimbus")
	if g.linger(f); f.HP == 5000 {
		t.Error("the light does not burn")
	}
	s.Effects.add(Effect{ID: "poisoned", Src: f.ID})
	s.HP = s.maxHP()
	fresh(g, s)
	if use(t, g, s, "layonhands"); s.Effects.has("poisoned") {
		t.Error("still poisoned")
	}
}

func TestRangerToTwenty(t *testing.T) {
	g, s, _ := level(t, "ranger", 20, "ogre")
	if s.Hero.prey() != "1d10" {
		t.Error("small mark")
	}
	use(t, g, s, "veil")
	if g.endTurn(); !s.Effects.has("unseen") {
		t.Error("seen too early")
	}
	for g.Acting() != s {
		g.endTurn()
	}
	if g.endTurn(); s.Effects.has("unseen") {
		t.Error("never seen again")
	}
}

func TestCastersToTwenty(t *testing.T) {
	// Land druids shield friends, and turn wild shapes into a slot.
	g, s, f := level(t, "druid", 20, "ogre")
	ac := s.Sheet().AC
	if use(t, g, s, "grove"); s.Sheet().AC != ac+2 {
		t.Error("no trees")
	}
	n := 2 * s.Uses["wild"]
	was := s.Slots[n-1]
	if use(t, g, s, "nature"); s.Slots[n-1] != was+1 || s.Uses["wild"] != 0 {
		t.Errorf("slots %v", s.Slots)
	}

	// Dragon wings cross rough ground.
	g, s, _ = level(t, "sorcerer", 20, "ogre")
	if use(t, g, s, "wings"); !s.Effects.has("flying") || g.Combat.Turn.Steps < 12 {
		t.Errorf("%d steps", g.Combat.Turn.Steps)
	}

	// Overchannel does the most damage and hurts from the second time on.
	g, s, f = caster(t, "wizard", "ogre", "fireball")
	s.Hero.Level = 14
	f.HP, f.Max = 900, 900
	for i := range 2 {
		s.Effects.add(Effect{ID: "trick", Src: "overchannel"})
		hp := s.HP
		fresh(g, s)
		s.Slots[2] = 2
		g.Combat.Spots[f.ID] = at(4, 3)
		if cast(t, g, s, Action{Spell: "fireball"}); (s.HP < hp) != (i == 1) {
			t.Errorf("round %d: from %d to %d", i, hp, s.HP)
		}
	}
	if f.HP > 900-24*2 {
		t.Errorf("weak: %d", f.HP)
	}

	// A bard's words reach a second foe.
	g, s, f = level(t, "bard", 20, "ogre")
	x := &Foe{ID: "x", Type: "ogre", Name: "Other", HP: 50, Max: 50}
	g.Combat.Foes = append(g.Combat.Foes, x)
	g.Combat.Spots["x"] = g.Combat.Spots[f.ID] - 1
	g.Combat.Foes = append(g.Combat.Foes, &Foe{ID: "y", Type: "ogre", Name: "Far", HP: 50, Max: 50})
	g.Combat.Spots["y"] = at(0, 0)
	f.HP = 50
	if cast(t, g, s, Action{Spell: "power-word-kill", Target: f.ID}); f.alive() || x.alive() {
		t.Error("the word is weak")
	}

	// The fiend's warlock.
	g, s, f = level(t, "warlock", 14, "ogre")
	eventually(t, "goes through hell", func() bool {
		s.Uses["hell"], f.HP = 1, 500
		s.Effects.drop("trick")
		s.Effects.add(Effect{ID: "trick", Src: "hell"})
		fresh(g, s)
		g.strike(s, f, s.Sheet().Attacks[0])
		return f.Effects.has("stunned")
	})
}

func TestBoons(t *testing.T) {
	boon := func(id string) (*Party, *Seat, *Foe) {
		g, s, f := level(t, "fighter", 19, "ogre")
		s.Hero.Picks = map[string][]string{"boon": {id}}
		s.Uses = freshUses(s.Hero, s.Sheet())
		return g, s, f
	}
	g, s, f := boon("prowess")
	fresh(g, s)
	if !g.strike(s, f, s.Sheet().Attacks[0]) {
		t.Error("missed with prowess")
	}
	g, s, _ = boon("night")
	g.Combat.Scene = "crypt"
	if g.hurtHero(s, 20, "fire", "x") != 10 {
		t.Error("the shadows do not protect")
	}
	if use(t, g, s, "merge"); !s.Effects.has("invisible") {
		t.Error("seen")
	}
	g, s, _ = boon("travel")
	g.Combat.Turn.Action = 0
	from := g.Combat.Spots[s.ID]
	if use(t, g, s, "blinksteps"); g.Combat.Spots[s.ID] == from {
		t.Error("did not step")
	}
	_, s, _ = boon("fate")
	if s.Uses["fate"] != 1 {
		t.Error("no fate")
	}
}

func TestEpicSpells(t *testing.T) {
	g, s, f := caster(t, "wizard", "ogre", "time-stop", "maze", "power-word-kill", "power-word-stun", "flesh-to-stone", "chain-lightning", "prismatic-spray", "weird", "globe-of-invulnerability", "mind-blank", "foresight", "irresistible-dance")
	cast(t, g, s, Action{Spell: "time-stop"})
	n := g.Combat.Turn.Frozen
	if n < 1 || g.Combat.Turn.Action != 1 {
		t.Fatalf("%+v", g.Combat.Turn)
	}
	if g.endTurn(); g.Combat.Turn.ID != s.ID || g.Combat.Turn.Frozen != n-1 {
		t.Errorf("%+v", g.Combat.Turn)
	}
	g.hurtFoe(f, 1, "fire")
	if g.Combat.Turn.Frozen != 0 {
		t.Error("time does not go on")
	}

	f.HP = 500
	if cast(t, g, s, Action{Spell: "power-word-kill", Target: f.ID}); !f.alive() || f.HP == 500 {
		t.Errorf("%d HP", f.HP)
	}
	if cast(t, g, s, Action{Spell: "power-word-stun", Target: f.ID}); f.Effects.has("stunned") {
		t.Error("too strong to stun")
	}
	f.HP = 100
	if cast(t, g, s, Action{Spell: "power-word-stun", Target: f.ID}); !f.Effects.has("stunned") {
		t.Error("not stunned")
	}
	f.Effects = nil
	curse(t, g, s, f, "flesh-to-stone")
	eventually(t, "stone", func() bool { g.shake(f); return f.Effects.has("petrified") })
	g.endConc(s)
	if f.Effects.has("petrified") {
		t.Error("stone for ever")
	}
	f.Type = "archmage" // clever enough for a maze
	cast(t, g, s, Action{Spell: "maze", Target: f.ID})
	eventually(t, "finds the way out", func() bool { g.shake(f); return !f.Effects.has("banished") })
	if cast(t, g, s, Action{Spell: "mind-blank"}); g.hurtHero(s, 20, "psychic", "x") != 0 {
		t.Error("the mind is not blank")
	}
	curse(t, g, s, f, "irresistible-dance")
	if a, err := g.aim(s, f, s.Sheet().Attacks[0]); err != nil && a.Adv > 0 {
		t.Error("easy to hit while dancing")
	}

	f.HP = 500
	f.Defies = 1
	f.Effects = nil
	eventually(t, "defies", func() bool {
		cast(t, g, s, Action{Spell: "irresistible-dance", Target: f.ID})
		return f.Defies == 0
	})
}

// Whatever a class knows at the top must work when it is pressed.
func TestEveryPowerWorks(t *testing.T) {
	for cls := range rules.Classes {
		for _, lv := range []int{11, 14, 17, 20} {
			g, s, _ := level(t, cls, lv, "ogre")
			for _, a := range g.abilities(s) {
				if a.Off != "" || a.Left == 0 || a.ID == "layonhands" {
					continue
				}
				g, s, _ := level(t, cls, lv, "ogre")
				if _, _, err := g.heroAct(s, Action{Type: "ability", ID: a.ID}); err != nil {
					t.Errorf("%s %d: %s: %v", cls, lv, a.ID, err)
				}
			}
		}
	}
}
