package game

import (
	"maps"
	"slices"
	"strconv"
	"testing"
)

// Parties of every class fight strong foes, and nothing breaks.
func TestHighLevelFights(t *testing.T) {
	classes, species := slices.Sorted(maps.Keys(rules.Classes)), slices.Sorted(maps.Keys(rules.Species))
	foes := slices.DeleteFunc(slices.Clone(monsterKeys), func(id string) bool { return rules.Monsters[id].XP < 700 })
	for _, level := range []int{6, 8, 10, 12, 14, 16, 18, 20} {
		t.Run(strconv.Itoa(level), func(t *testing.T) { t.Parallel(); highFights(t, level, foes, classes, species) })
	}
}

func highFights(t *testing.T, level int, foes, classes, species []string) {
	fights, wins := 0, 0
	{
		for i, monster := range foes {
			if rules.Monsters[monster].XP > 4*budget[level] || level > 10 && rules.Monsters[monster].XP < budget[level]/2 {
				continue
			}
			var party []*Hero
			for j := range 4 {
				party = append(party, hero(t, species[(i+j)%9], classes[(i+j*3)%12], "soldier", rules.XPFor[level]))
			}
			g := newGame([]string{"English", Indonesian}[i%2], 0, party...)
			if err := g.startFight([]Group{{Monster: monster, Count: Num(max(1, 3*budget[level]/rules.Monsters[monster].XP))}}); err != nil {
				t.Fatal(err)
			}
			for turn := 0; turn < 900 && g.Combat != nil; turn++ {
				s, _ := g.Seat(g.Combat.Turn.ID)
				if act := press(g, s); true {
					if _, _, err := g.heroAct(s, act); err != nil {
						t.Fatalf("%s %d: %+v: %v", s.Hero.Cls, level, act, err)
					}
				}
				sane(t, g)
			}
			if fights++; slices.Contains(g.Cleared, g.Place) {
				wins++
			} else {
				t.Logf("level %d lost against %s", level, monster)
			}
		}
	}
	t.Logf("%d of %d fights won", wins, fights)
	if wins*100 < fights*60 {
		t.Errorf("only %d of %d fights won", wins, fights)
	}
}

// level gives a class a full turn next to a tough foe.
func level(t *testing.T, cls string, n int, monster string) (*Party, *Seat, *Foe) {
	return ready(t, cls, rules.XPFor[n], monster)
}

func TestTablesReachLevelTwenty(t *testing.T) {
	if len(rules.XPFor) != 21 || !slices.IsSorted(rules.XPFor) {
		t.Errorf("XP: %v", rules.XPFor)
	}
	for id, c := range rules.Classes {
		if c.Cast != "" && (len(c.Slots) != 21 || len(c.Prepared) != 21 || !slices.IsSorted(c.Prepared)) {
			t.Errorf("%s: %d slots, %v", id, len(c.Slots), c.Prepared)
		}
		if h := hero(t, "human", id, "soldier", rules.XPFor[8]); len(h.picks("asi")) != h.points() || h.points() != map[string]int{"fighter": 6}[id]+4*b2i(id != "fighter") {
			t.Errorf("%s: %v, %d points", id, h.picks("asi"), h.points())
		}
	}
}

// A hero whose player never chose keeps everything on a new level.
func TestLevelsOnlyAdd(t *testing.T) {
	for _, cls := range slices.Sorted(maps.Keys(rules.Classes)) {
		h := hero(t, "human", cls, "soldier", rules.XPFor[5])
		was, sh := h.magic(), NewSheet(h, nil)
		h.gainXP(rules.XPFor[10])
		now := NewSheet(h, nil)
		h.gainXP(rules.XPFor[20])
		for k, v := range NewSheet(h, nil).Scores {
			if v < now.Scores[k] || v > 25 {
				t.Errorf("%s at 20: %s %d", cls, k, v)
			}
		}
		for _, id := range was {
			if !slices.Contains(h.magic(), id) {
				t.Errorf("%s forgets %s", cls, id)
			}
		}
		for k, v := range sh.Scores {
			if now.Scores[k] < v || now.Scores[k] > 20 {
				t.Errorf("%s: %s from %d to %d", cls, k, v, now.Scores[k])
			}
		}
	}
}

func TestRageGrows(t *testing.T) {
	g, s, f := level(t, "barbarian", 10, "ogre")
	use(t, g, s, "rage")
	if g.Combat.Turn.Steps <= 6 {
		t.Error("no pounce")
	}
	g.suffer(f, s, "scared", 15, 0)
	if s.Effects.has("scared") {
		t.Error("rage knows fear")
	}
	use(t, g, s, "reckless")
	use(t, g, s, "trick:forceful")
	for range 100 {
		g.Combat.Spots[f.ID] = at(3, 4)
		if fresh(g, s); g.strike(s, f, s.Sheet().Attacks[0]) {
			break
		}
	}
	if g.Combat.Spots[f.ID] != at(3, 1) {
		t.Errorf("the foe is at %d", g.Combat.Spots[f.ID])
	}
	g.Combat.Spots[f.ID], g.Combat.Reacted = at(3, 4), nil
	for range 100 {
		if s.HP = 500; told(g, "strikes right back") {
			return
		}
		g.foeStrike(f, s, f.monster().Attack)
	}
	t.Error("no retaliation")
}

func TestPaladinAuras(t *testing.T) {
	g, f := arena(t, "ogre", at(4, 4), []int{at(4, 6), at(3, 6)}, hero(t, "human", "paladin", "soldier", rules.XPFor[10]), hero(t, "human", "wizard", "soldier", 0))
	s, pal := g.Seats[0], g.Seats[1]
	if g.guardian(pal, 6) != s {
		t.Error("the aura does not reach a friend")
	}
	g.suffer(f, pal, "scared", 30, 0)
	if g.suffer(f, pal, "lured", 30, 0); pal.Effects.has("scared", "lured") {
		t.Error("the aura gives no courage")
	}
	if g.Combat.Spots[pal.ID] = at(0, 0); g.guardian(pal, 6) != nil {
		t.Error("the aura reaches everywhere")
	}
	for range 100 {
		s.Uses["channel"] = 2
		fresh(g, s)
		if use(t, g, s, "abjure"); f.Effects.has("cowed") {
			break
		}
	}
	was := g.Combat.Spots[f.ID]
	if g.foeTurn(f); g.Combat.Spots[f.ID] != was {
		t.Error("a cowed foe comes closer")
	}
	if g.hurtFoe(f, 1, "fire"); f.Effects.has("cowed") {
		t.Error("pain does not end the awe")
	}
}

func TestEvasionAndIndomitable(t *testing.T) {
	g, s, f := level(t, "rogue", 7, "ogre")
	for range 200 {
		if hp := s.HP; true {
			if g.blast(s, 20, "dex", 15, "fire", "Fire", f.Name); hp-s.HP > 10 {
				t.Fatalf("lost %d", hp-s.HP)
			}
		}
	}
	if !told(g, "Evasion") {
		t.Error("never unharmed")
	}
	g, s, _ = level(t, "fighter", 9, "ogre")
	for range 50 {
		if g.heroSave(s, "wis", 25, "", false); s.Uses["indomitable"] == 0 {
			return
		}
	}
	t.Error("never indomitable")
}

func TestTacticalMaster(t *testing.T) {
	g, s, f := level(t, "fighter", 9, "ogre")
	use(t, g, s, "trick:m-sap")
	for range 100 {
		if g.strike(s, f, s.Sheet().Attacks[0]); f.Effects.has("sapped") {
			return
		}
	}
	t.Error("the foe is not disturbed")
}

func TestMonkOfLevelTen(t *testing.T) {
	g, s, f := level(t, "monk", 10, "wraith")
	use(t, g, s, "patient")
	if s.Temp < 2 {
		t.Error("no temporary hit points")
	}
	s.HP = 1
	fresh(g, s)
	if use(t, g, s, "whole"); s.HP < 2 {
		t.Error("not whole")
	}
	s.Effects.add(Effect{ID: "poisoned", Src: f.ID})
	if g.endTurn(); s.Effects.has("poisoned") && !told(g, "poisoned") {
		t.Error("the poison stays")
	}
	if a := s.Sheet().fist; a.Dmg != "1d8" {
		t.Errorf("fists do %s", a.Dmg)
	}
}

func TestMagicOfHigherLevels(t *testing.T) {
	// Two kinds of metamagic at once, while Innate Sorcery lasts.
	g, s, f := level(t, "sorcerer", 7, "ogre")
	use(t, g, s, "sorcery")
	use(t, g, s, "meta:quickened")
	if use(t, g, s, "meta:empowered"); len(s.metas()) != 2 {
		t.Errorf("metamagic: %v", s.metas())
	}
	s.Uses["sorcery"] = 0
	s.Effects.drop("sorcery")
	fresh(g, s)
	if use(t, g, s, "resorcery"); s.Uses["points"] != 5 || !s.Effects.has("sorcery") {
		t.Errorf("%d points left", s.Uses["points"])
	}
	if !slices.Contains(s.Sheet().Resist, "fire") {
		t.Error("no elemental affinity")
	}

	// A wizard's blast spares friends.
	w := hero(t, "human", "wizard", "soldier", rules.XPFor[6])
	w.Spells = append([]string{"fireball"}, w.Spells...)
	g, f = arena(t, "ogre", at(4, 3), []int{at(4, 8), at(4, 4)}, w, hero(t, "human", "fighter", "soldier", 0))
	if cast(t, g, g.Seats[0], Action{Spell: "fireball"}); f.HP == 500 || g.Seats[1].HP != 500 {
		t.Errorf("foe %d, friend %d", f.HP, g.Seats[1].HP)
	}

	// A druid's first spell of the land each day is free, then it takes a slot.
	g, s, _ = level(t, "druid", 6, "ogre")
	slots := slices.Clone(s.Slots)
	cast(t, g, s, Action{Spell: "misty-step"})
	if !slices.Equal(s.Slots, slots) || s.Uses["circle"] != 0 {
		t.Errorf("slots %v of %v", s.Slots, slots)
	}

	// The god of a cleric casts the chosen spell once.
	c := hero(t, "human", "cleric", "soldier", rules.XPFor[10])
	x := NewSeat(c, "x", "P")
	if x.Free["flame-strike"] != 1 || !x.Sheet().knows("flame-strike") {
		t.Errorf("free: %v", x.Free)
	}
	p := newGame("English", 0, c)
	if _, _, err := p.heroAct(p.Seats[0], Action{Type: "choose", ID: "intervention", Picks: []string{"raise-dead"}}); err != nil || p.Seats[0].Free["raise-dead"] != 1 || p.Seats[0].Free["flame-strike"] != 0 {
		t.Errorf("%v: %v", err, p.Seats[0].Free)
	}
}

func TestInvocationsThatNeedAnother(t *testing.T) {
	h := hero(t, "human", "warlock", "soldier", rules.XPFor[9])
	h.Picks = map[string][]string{"invocations": {"blade"}}
	if x := h.choices()[0]; !slices.Contains(h.offer(x), "thirsting") {
		t.Errorf("offers %v", h.offer(x))
	}
	h.Picks["invocations"] = []string{"blade", "thirsting", "lifedrinker"}
	if NewSheet(h, nil).AttacksPerTurn != 2 {
		t.Error("the blade does not thirst")
	}
	h.Picks = nil
	if h.has("thirsting") {
		t.Error("thirst without a blade")
	}
}

func TestTrollsHeal(t *testing.T) {
	g, f := arena(t, "troll", at(4, 1), []int{at(4, 8), at(3, 8)}, hero(t, "human", "wizard", "soldier", 0), hero(t, "human", "wizard", "soldier", 0))
	f.HP = 400
	if g.foeTurn(f); f.HP != 415 {
		t.Errorf("%d HP", f.HP)
	}
	g.hurtFoe(f, 5, "fire")
	if g.foeTurn(f); f.HP != 410 {
		t.Errorf("%d HP after fire", f.HP)
	}
	if g.foeTurn(f); f.HP != 425 {
		t.Errorf("%d HP later", f.HP)
	}
}

func TestSpellsOfLevelsFourAndFive(t *testing.T) {
	g, s, f := caster(t, "wizard", "ogre", "banishment", "confusion", "stoneskin", "fire-shield")
	pal := g.Seats[1]
	curse(t, g, s, f, "banishment")
	if _, err := g.aim(s, f, s.Sheet().Attacks[0]); err == nil || slices.ContainsFunc(g.bodies(), func(b body) bool { return b.id == f.ID }) {
		t.Error("a banished foe is still around")
	}
	if g.endConc(s); f.Effects.has("banished") {
		t.Error("the foe never returns")
	}
	if cast(t, g, s, Action{Spell: "stoneskin", Target: pal.ID}); !slices.Contains(pal.Sheet().Resist, "slashing") {
		t.Error("soft skin")
	}
	cast(t, g, s, Action{Spell: "fire-shield"})
	g.Combat.Spots[f.ID] = at(4, 5)
	for range 100 {
		if s.HP = 500; f.HP < 500 {
			break
		}
		g.foeStrike(f, s, f.monster().Attack)
	}
	if f.HP == 500 {
		t.Error("the shield is cold")
	}

	g, s, f = caster(t, "cleric", "ogre", "death-ward", "aura-of-life")
	cast(t, g, s, Action{Spell: "death-ward"})
	s.HP = 5
	if g.hurtHero(s, 50, "fire", "x"); s.HP != 1 || s.Effects.has("deathward") {
		t.Errorf("%d HP", s.HP)
	}
}

// A dominated foe turns on its friends.
func TestDominated(t *testing.T) {
	g, f := arena(t, "ogre", at(4, 4), []int{at(4, 9)}, hero(t, "human", "wizard", "soldier", 0))
	x := &Foe{ID: "x", Type: "ogre", Name: "Friend", HP: 500, Max: 500}
	g.Combat.Foes = append(g.Combat.Foes, x)
	g.Combat.Spots["x"] = at(4, 1)
	f.Effects.add(Effect{ID: "dominated", Src: "p0", DC: 30})
	for range 50 {
		if g.foeTurn(f); x.HP < 500 {
			return
		}
	}
	t.Error("it never attacks its friend")
}
