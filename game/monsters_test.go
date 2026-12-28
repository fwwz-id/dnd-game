package game

import (
	"slices"
	"testing"
)

// until gives a foe turns until something has happened.
func until(t *testing.T, g *Party, f *Foe, what string, done func() bool) {
	t.Helper()
	for range 300 {
		g.Combat.Reacted = nil
		for _, s := range g.Seats {
			s.HP = 500
		}
		if g.foeTurn(f); done() {
			return
		}
	}
	t.Fatalf("%s never %s", f.Type, what)
}

func TestMonstersAreSound(t *testing.T) {
	does := []string{"", "grappled", "restrained", "prone", "poisoned", "paralyzed", "drained", "lured", "scared"}
	for id, m := range rules.Monsters {
		for _, b := range []*Blow{&m.Attack, m.Shot, m.Opener, m.Extra} {
			if b != nil && (b.Range < 1 || !slices.Contains(does, b.Does) || (b.Does == "grappled" || b.Does == "paralyzed") && b.DC == 0) {
				t.Errorf("%s: %+v", id, *b)
			}
		}
		if k := m.Trick; k != nil && (k.Range < 1 || k.DC == 0 || k.Does == "" && k.Dmg == "" || !slices.Contains(does, k.Does) || !slices.Contains(AbilityKeys, k.Save)) {
			t.Errorf("%s: %+v", id, *k)
		}
		if m.Opener != nil && m.Opener.Does == "" {
			t.Errorf("%s would never stop opening", id)
		}
	}
}

// Every monster must be playable to the end of a fight, alone and against a party.
func TestEveryMonsterFights(t *testing.T) {
	for _, id := range monsterKeys {
		for _, size := range []int{1, 3} {
			var party []*Hero
			for _, cls := range []string{"fighter", "druid", "rogue"}[:size] {
				party = append(party, hero(t, "human", cls, "soldier", 900))
			}
			g := newGame(Indonesian, 0, party...)
			if err := g.startFight([]Group{{Monster: id, Count: 2}, {Monster: "goblin-boss", Count: 1}}); err != nil {
				t.Fatal(err)
			}
			for turn := 0; g.Combat != nil && g.Status == "playing"; turn++ {
				if turn > 600 || g.Combat.Turn == nil {
					t.Fatalf("%s: stuck on turn %d", id, turn)
				}
				s, _ := g.Seat(g.Combat.Turn.ID)
				act := press(g, s)
				if err := play(g, s, act, nil); err != nil {
					t.Fatalf("%s: %+v: %v", id, act, err)
				}
				sane(t, g)
			}
			for _, s := range g.Seats {
				if s.Effects.has("grappled", "restrained", "prone", "poisoned", "paralyzed", "lured", "deaf", "scared", "braced") {
					t.Errorf("%s: the fight still bothers a hero: %v", id, s.Effects)
				}
			}
		}
	}
}

func TestHeldFast(t *testing.T) {
	g, f := arena(t, "bugbear-warrior", at(3, 4), []int{at(3, 5), at(7, 9)}, hero(t, "human", "fighter", "soldier", 900), hero(t, "human", "cleric", "acolyte", 900))
	s, x := g.Seats[0], g.Seats[1]
	until(t, g, f, "grabs", func() bool { return s.heldBy(f) || x.heldBy(f) })
	if !s.heldBy(f) {
		s, x = x, s
	}
	g.Combat.Turn = &Turn{ID: s.ID, Action: 1, Bonus: 1, Steps: 6}
	if len(g.board(s).Reach) > 0 {
		t.Error("a held hero can walk")
	}
	was := g.Combat.Spots[f.ID]
	if g.foeTurn(f); g.Combat.Spots[f.ID] != was {
		t.Error("the bugbear drags its catch around")
	}
	for range 100 {
		g.Combat.Turn = &Turn{ID: s.ID, Action: 1, Bonus: 1, Steps: 6}
		if err := g.useAbility(s, Action{ID: "free"}); err != nil {
			t.Fatal(err)
		}
		if !s.heldBy(f) {
			break
		}
	}
	if s.heldBy(f) || len(g.board(s).Reach) == 0 {
		t.Error("nobody can break free")
	}
	g.suffer(f, s, "grappled", 12, 0)
	if g.push(f, g.Combat.Spots[s.ID], 3); s.heldBy(f) && apart(g.Combat.Spots[f.ID], g.Combat.Spots[s.ID]) <= 2 {
		t.Skip("no room to push")
	}
	if g.loosen(); s.heldBy(f) {
		t.Error("the grip lasts from afar")
	}
}

func TestKnockedDown(t *testing.T) {
	g, f := arena(t, "wolf", at(3, 4), []int{at(3, 5)}, hero(t, "human", "fighter", "soldier", 0))
	s := g.Seats[0]
	until(t, g, f, "trips", func() bool { return s.Effects.has("prone") })
	if a, _ := g.aim(s, f, s.Sheet().Attacks[0]); a.Adv != -1 {
		t.Error("a fallen hero fights as well as before")
	}
	if g.steps(s) != 3 {
		t.Errorf("getting up leaves %d squares", g.steps(s))
	}
	if g.rise(s); s.Effects.has("prone") || g.Combat.Turn.Steps != 3 {
		t.Error("the hero does not get up")
	}
}

func TestSong(t *testing.T) {
	g, f := arena(t, "harpy", at(3, 1), []int{at(3, 9), at(5, 9)}, hero(t, "human", "fighter", "soldier", 0), hero(t, "human", "rogue", "soldier", 0))
	s := g.Seats[0]
	until(t, g, f, "enchants", func() bool {
		if !s.Effects.has("lured") {
			s.Effects.drop("deaf")
		}
		return s.Effects.has("lured")
	})
	g.Combat.Spots[f.ID], g.Combat.Spots[s.ID] = at(3, 1), at(3, 9)
	g.Combat.Order, g.Combat.At = []Order{{ID: s.ID, Hero: true}, {ID: g.Seats[1].ID, Hero: true}}, -1
	g.Seats[1].Effects = nil
	if g.advance(); g.Combat.Turn.ID != g.Seats[1].ID || apart(g.Combat.Spots[f.ID], g.Combat.Spots[s.ID]) > 3 {
		t.Errorf("an enchanted hero does as they like: %d", g.Combat.Spots[s.ID])
	}
	g.suffer(f, s, "lured", 11, 0)
	f.HP = 0
	if g.loosen(); s.Effects.has("lured") {
		t.Error("a dead harpy still sings")
	}
}

func TestDrain(t *testing.T) {
	g, f := arena(t, "specter", at(3, 4), []int{at(3, 5)}, hero(t, "human", "fighter", "soldier", 900))
	s := g.Seats[0]
	full := NewSheet(s.Hero, nil).HPMax
	until(t, g, f, "drains", func() bool { return s.maxHP() < full })
	if s.HP > s.maxHP() || s.maxHP() < 1 {
		t.Errorf("%d of %d hit points", s.HP, s.maxHP())
	}
	g.endFight()
	if s.catchBreath(); s.maxHP() == full {
		t.Error("a short rest brings life back")
	}
	if g.sleep(); s.maxHP() != full || s.HP != full {
		t.Errorf("a long rest does not bring life back: %d of %d, not %d, dead %v", s.HP, s.maxHP(), full, s.Dead)
	}
}

func TestGhoulsSpareElves(t *testing.T) {
	g, f := arena(t, "ghoul", at(3, 4), []int{at(3, 5)}, hero(t, "human", "fighter", "soldier", 0))
	until(t, g, f, "paralyses", func() bool { return g.Seats[0].Effects.has("paralyzed") })
	g, f = arena(t, "ghoul", at(3, 4), []int{at(3, 5)}, hero(t, "elf", "fighter", "soldier", 0))
	for range 100 {
		if g.foeTurn(f); g.Seats[0].Effects.has("paralyzed") {
			t.Fatal("a ghoul paralyses an elf")
		}
		g.Seats[0].HP = 500
	}
}

func TestBossesDefendThemselves(t *testing.T) {
	g, f := arena(t, "goblin-boss", at(3, 4), []int{at(3, 5)}, hero(t, "human", "fighter", "soldier", 0))
	pal := &Foe{ID: "pal", Type: "goblin-warrior", Name: "Pal", HP: 500, Max: 500}
	g.Combat.Foes = append(g.Combat.Foes, pal)
	g.Combat.Spots["pal"] = at(3, 3)
	g.strike(g.Seats[0], f, g.Seats[0].Sheet().Attacks[0])
	if f.HP != 500 || g.Combat.Spots["pal"] != at(3, 4) || g.Combat.Spots[f.ID] != at(3, 3) {
		t.Error("the boss takes the blow itself")
	}
	g, f = arena(t, "bandit-captain", at(3, 4), []int{at(3, 5)}, hero(t, "human", "fighter", "soldier", 0))
	for range 300 {
		g.Combat.Reacted = nil
		if g.strike(g.Seats[0], f, g.Seats[0].Sheet().Attacks[0]); told(g, "parries") {
			return
		}
	}
	t.Error("the captain never parries")
}
