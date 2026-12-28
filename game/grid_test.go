package game

import (
	"slices"
	"strings"
	"testing"
)

func at(x, y int) int { return y*cols + x }

// arena is a fight on an empty board with everyone where the test wants them.
func arena(t *testing.T, monster string, foe int, spots []int, heroes ...*Hero) (*Party, *Foe) {
	t.Helper()
	g := newGame("English", 0, heroes...)
	for _, s := range g.Seats {
		s.HP = 500
	}
	if err := g.startFight([]Group{{Monster: monster, Count: 1}}); err != nil {
		t.Fatal(err)
	}
	c, f := g.Combat, g.Combat.Foes[0]
	f.HP, f.Max, f.Breath = 500, 500, false
	c.Map, c.Reacted = slices.Repeat([]string{"........"}, rows), nil
	for i, s := range g.Seats {
		s.HP, s.Effects = 500, nil
		c.Spots[s.ID] = spots[i]
	}
	c.Spots[f.ID] = foe
	c.At = slices.IndexFunc(c.Order, func(o Order) bool { return o.ID == "p0" })
	c.Turn = &Turn{ID: "p0", Action: 1, Bonus: 1, Steps: 6}
	return g, f
}

func TestMaps(t *testing.T) {
	if len(boards) != len(rules.Scenes) {
		t.Errorf("%d maps for %d scenes", len(boards), len(rules.Scenes))
	}
	for _, scene := range rules.Scenes {
		m := boards[scene]
		if len(m) != rows {
			t.Fatalf("%s has %d rows", scene, len(m))
		}
		g, f := arena(t, "ogre", at(0, 0), []int{at(4, 8)}, hero(t, "dwarf", "fighter", "soldier", 0))
		g.Combat.Map = m
		floor, top, bottom := 0, 0, 0
		for sq := range cols * rows {
			if len(m[sq/cols]) != cols {
				t.Fatalf("%s, row %d: %q", scene, sq/cols, m[sq/cols])
			}
			if !solid(g.Combat.tile(sq)) {
				floor++
				if sq/cols >= 1 && sq/cols <= 3 {
					top++
				} else if sq/cols >= 7 {
					bottom++
				}
			}
		}
		f.HP = 0
		g.put("p0", at(4, 8))
		if n := len(g.ways("p0", 99, true)); n != floor || top < 10 || bottom < 10 {
			t.Errorf("%s: %d of %d squares can be reached, %d at the top, %d at the bottom", scene, n, floor, top, bottom)
		}
	}
}

func TestWalking(t *testing.T) {
	g, f := arena(t, "ogre", at(3, 4), []int{at(3, 6)}, hero(t, "dwarf", "fighter", "soldier", 0))
	c, s := g.Combat, g.Seats[0]
	c.Map = slices.Clone(c.Map)
	c.Map[5], c.Map[7] = "..#r....", "###r####"
	ways := g.ways("p0", 6, false)
	for sq, want := range map[int]int{at(3, 5): 2, at(4, 5): 1, at(3, 7): 2, at(3, 8): 3, at(2, 8): 4, at(5, 4): 2, at(2, 4): 0, at(1, 5): 3, at(2, 3): 0} {
		if ways[sq].cost != want && want > 0 {
			t.Errorf("to %d,%d: %d steps, want %d", sq%cols, sq/cols, ways[sq].cost, want)
		}
	}
	for _, sq := range []int{c.Spots[f.ID], at(2, 5)} {
		if _, ok := ways[sq]; ok {
			t.Errorf("walked into %d", sq)
		}
		if err := play(g, s, Action{Type: "walk", At: &sq}, nil); err == nil {
			t.Errorf("walked to %d", sq)
		}
	}
	// Up to the ogre, then away from it.
	for _, step := range []struct{ to, left, reacted int }{{at(4, 5), 5, 0}, {at(4, 6), 4, 1}, {at(4, 5), 3, 1}, {at(4, 6), 2, 1}} {
		if err := play(g, s, Action{Type: "walk", At: &step.to}, nil); err != nil || c.Turn.Steps != step.left || len(c.Reacted) != step.reacted || c.Spots["p0"] != step.to {
			t.Errorf("%+v: %v, %+v, reacted %v", step, err, c.Turn, c.Reacted)
		}
	}
	c.Reacted, c.Turn.Steps, c.Spots["p0"] = nil, 6, at(4, 5)
	view := g.board(s)
	if i := slices.IndexFunc(view.Reach, func(q squareView) bool { return q.At == at(4, 6) }); !slices.Equal(view.Reach[i].Risk, []string{f.ID}) {
		t.Errorf("no warning: %+v", view.Reach[i])
	}
	play(g, s, Action{Type: "ability", ID: "disengage"}, nil)
	to := at(4, 6)
	if play(g, s, Action{Type: "walk", At: &to}, nil); len(c.Reacted) != 0 || c.Spots["p0"] != to {
		t.Error("the ogre hits a hero who disengaged")
	}
	c.Reacted, c.Turn.Free, c.Spots["p0"], s.HP = nil, false, at(4, 5), 1
	for range 200 {
		if c.Turn == nil || g.Combat == nil || s.HP == 0 {
			break
		}
		c.Reacted, c.Spots["p0"], c.Turn.Steps = nil, at(4, 5), 6
		play(g, s, Action{Type: "walk", At: &to}, nil)
	}
	if s.HP > 0 && g.Combat != nil {
		t.Error("a free attack never lands")
	}
}

func TestSight(t *testing.T) {
	g, _ := arena(t, "ogre", at(0, 0), []int{at(7, 9)}, hero(t, "dwarf", "fighter", "soldier", 0))
	g.Combat.Map = []string{
		"........",
		"........",
		"...#....",
		"...A....",
		"...O....",
		"..##....",
		"........",
		"........",
		"........",
		"........",
	}
	for _, c := range []struct {
		from, to, cover int
		ok              bool
	}{
		{at(1, 1), at(6, 1), 0, true},
		{at(1, 2), at(6, 2), 0, false}, // a pillar in the middle of the line
		{at(1, 3), at(6, 3), 2, true},  // a table
		{at(1, 4), at(6, 4), 0, true},  // over the water
		{at(2, 2), at(3, 1), 0, true},  // around a corner
		{at(3, 0), at(3, 9), 0, false},
	} {
		if cover, ok := g.sight(c.from, c.to); cover != c.cover && ok || ok != c.ok {
			t.Errorf("%d to %d: %d %v", c.from, c.to, cover, ok)
		}
	}
	if g.Combat.Spots["p0"] = at(6, 6); g.unseen(g.Seats[0]) {
		t.Error("hidden in plain sight")
	}
	g.Combat.Spots["p0"], g.Combat.Spots[g.Combat.Foes[0].ID] = at(3, 6), at(3, 0)
	if !g.unseen(g.Seats[0]) {
		t.Error("nothing to hide behind a wall for")
	}
}

func TestAreas(t *testing.T) {
	g, _ := arena(t, "ogre", at(4, 4), []int{at(4, 6)}, hero(t, "dwarf", "fighter", "soldier", 0))
	c := g.Combat
	for _, x := range []struct {
		shape       string
		size, at, n int
	}{{"cone", 0, 0, 7}, {"cone", 0, 1, 6}, {"wave", 0, 0, 9}, {"wave", 0, 5, 9}, {"ball", 1, 4*9 + 4, 4}, {"ball", 2, 4*9 + 4, 12}, {"cube", 4, 4*9 + 4, 16}, {"ball", 4, 0, 13}} {
		if got := c.cells(x.shape, x.size, at(4, 6), x.at); len(got) != x.n {
			t.Errorf("%+v covers %d: %v", x, len(got), got)
		}
	}
	c.Map = slices.Clone(c.Map)
	c.Map[5] = "########"
	if got := c.cells("cone", 0, at(4, 6), 0); got != nil {
		t.Errorf("fire through a wall: %v", got)
	}
}

func TestReachAndHelp(t *testing.T) {
	fighter := hero(t, "dwarf", "fighter", "soldier", 0)
	g, f := arena(t, "ogre", at(3, 3), []int{at(3, 7), at(4, 4)}, fighter, hero(t, "elf", "wizard", "sage", 0))
	s, wizard := g.Seats[0], g.Seats[1]
	sword, javelin := s.Sheet().Attacks[0], s.Sheet().Attacks[2]
	if err := g.attack(s, Action{Weapon: sword.ID, Target: f.ID}); err == nil || g.Combat.Turn.Action != 1 {
		t.Error("a sword reaches four squares")
	}
	try := func(want int, what string, a Attack) {
		t.Helper()
		if got, err := g.aim(s, f, a); err != nil || got.Adv != want {
			t.Errorf("%s: %+v %v", what, got, err)
		}
	}
	try(0, "a throw in range", javelin)
	g.Combat.Spots[s.ID] = at(3, 9)
	try(0, "six squares", javelin)
	g.Combat.Spots[f.ID] = at(3, 2)
	try(-1, "a long throw", javelin)
	g.Combat.Spots[f.ID] = at(3, 3)
	g.Combat.Turn.ID = wizard.ID
	if err := g.useAbility(wizard, Action{ID: "help"}); err != nil {
		t.Error(err)
	}
	try(1, "with help", javelin)
	if a, _ := g.aim(wizard, f, wizard.Sheet().spell("fire-bolt")); a.Adv != -1 {
		t.Errorf("a wizard next to an ogre casts at ease: %+v", a)
	}
	g.Combat.Turn = &Turn{ID: s.ID, Action: 1}
	if g.strike(s, f, javelin); f.helped(s) {
		t.Error("help lasts for more than one attack")
	}
	g.Combat.Turn.Bonus = 1
	if err := g.drinkPotion(s, wizard.ID); err == nil {
		t.Error("potions fly across the room")
	}
	if !strings.Contains(g.userPrompt(""), "standing next to "+wizard.Hero.Name) {
		t.Error("the narrator does not know who stands where")
	}
}

func TestAnAreaHitsFriends(t *testing.T) {
	wizard := hero(t, "elf", "wizard", "sage", 0)
	wizard.Spells = append(wizard.Spells, "burning-hands")
	g, f := arena(t, "ogre", at(4, 4), []int{at(4, 6), at(4, 5)}, wizard, hero(t, "dwarf", "fighter", "soldier", 0))
	area := g.board(g.Seats[0]).Areas["burning-hands"][0]
	if !area.hits(f.ID) || !area.hits(g.Seats[1].ID) {
		t.Fatalf("%+v", area)
	}
	g.cast(g.Seats[0], Action{Spell: "burning-hands", At: &area.At})
	if f.HP == 500 || g.Seats[1].HP == 500 || g.Seats[0].HP != 500 {
		t.Errorf("ogre %d, friend %d, caster %d", f.HP, g.Seats[1].HP, g.Seats[0].HP)
	}
}

func TestFoesWalkShootAndKeepTheirDistance(t *testing.T) {
	who := hero(t, "dwarf", "fighter", "soldier", 0)
	g, f := arena(t, "zombie", at(3, 0), []int{at(3, 9)}, who)
	g.foeTurn(f)
	if y := g.Combat.Spots[f.ID] / cols; y != 8 {
		t.Errorf("a zombie runs 8 squares in its turn, not to row %d", y)
	}
	for range 30 {
		g, f = arena(t, "goblin-warrior", at(3, 6), []int{at(3, 8)}, who)
		f.Far = true
		g.foeTurn(f)
		if apart(g.Combat.Spots[f.ID], g.Combat.Spots["p0"]) < 4 || g.Combat.Spots[f.ID] == at(3, 6) {
			t.Errorf("a goblin with a bow stays close: %d", g.Combat.Spots[f.ID])
		}
		f.Far = false
		g.foeTurn(f)
		if apart(g.Combat.Spots[f.ID], g.Combat.Spots["p0"]) != 1 {
			t.Errorf("a goblin with a sword stays away: %d", g.Combat.Spots[f.ID])
		}
	}
	g, f = arena(t, "white-dragon-wyrmling", at(3, 1), []int{at(3, 8)}, who)
	f.Breath = true
	if g.foeTurn(f); f.Breath || g.Seats[0].HP == 500 {
		t.Error("the dragon does not come close enough to breathe")
	}
}

func TestHiding(t *testing.T) {
	g, f := arena(t, "ogre", at(3, 1), []int{at(3, 7)}, hero(t, "elf", "rogue", "criminal", 300))
	s := g.Seats[0]
	if err := g.useAbility(s, Action{ID: "hide"}); err == nil {
		t.Error("hid in the open")
	}
	g.Combat.Map = slices.Clone(g.Combat.Map)
	g.Combat.Map[5] = "..####.."
	for !s.Effects.has("hidden") {
		g.Combat.Turn.Bonus = 1
		if err := g.useAbility(s, Action{ID: "hide"}); err != nil {
			t.Fatal(err)
		}
	}
	g.Combat.Spots[s.ID] = at(0, 5)
	if a, _ := g.aim(s, f, s.Sheet().Attacks[1]); a.Adv != 1 {
		t.Errorf("%+v", a)
	}
	if g.foeTurn(f); s.Effects.has("hidden") {
		t.Error("the ogre looks straight at the rogue")
	}
}
