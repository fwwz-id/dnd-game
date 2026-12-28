package game

import (
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
)

// caster faces a monster at two squares with some spells, at level 3, or 5 when a spell needs it.
func caster(t *testing.T, cls, monster string, spells ...string) (*Party, *Seat, *Foe) {
	t.Helper()
	xp := 900
	for _, id := range spells {
		xp = max(xp, rules.XPFor[max(3, 2*rules.Spells[id].Level-1)])
	}
	h := hero(t, "human", cls, "soldier", xp)
	for _, id := range spells {
		if rules.Spells[id].Level == 0 {
			h.Cantrips = append([]string{id}, h.Cantrips...)
		} else {
			h.Spells = append([]string{id}, h.Spells...)
		}
	}
	g, f := arena(t, monster, at(4, 4), []int{at(4, 6), at(3, 6)}, h, hero(t, "human", "fighter", "soldier", 0))
	for _, id := range spells {
		if !g.Seats[0].Sheet().knows(id) {
			t.Fatalf("a %s cannot learn %s", cls, id)
		}
	}
	g.Seats[0].Slots = slices.Repeat([]int{9}, max(2, len(g.Seats[0].Slots)))
	return g, g.Seats[0], f
}

// fresh gives a hero a new turn.
func fresh(g *Party, s *Seat) {
	g.Combat.Turn = &Turn{ID: s.ID, Action: 1, Bonus: 1, Steps: 6}
	g.Combat.Reacted = nil
}

func cast(t *testing.T, g *Party, s *Seat, act Action) {
	t.Helper()
	fresh(g, s)
	if _, err := g.cast(s, act); err != nil {
		t.Fatalf("%s: %v", act.Spell, err)
	}
}

// curse casts a spell until its effect sticks.
func curse(t *testing.T, g *Party, s *Seat, f *Foe, spell string) {
	t.Helper()
	for range 200 {
		s.Slots = slices.Repeat([]int{9}, 9)
		if cast(t, g, s, Action{Spell: spell, Target: f.ID}); f.Effects.has(rules.Spells[spell].Effect) {
			return
		}
	}
	t.Fatalf("%s never works", spell)
}

func told(g *Party, what string) bool {
	return slices.ContainsFunc(g.Log, func(e *Entry) bool { return strings.Contains(e.Text, what) })
}

func TestEverySpellIsSound(t *testing.T) {
	for id, sp := range rules.Spells {
		if sp.Name == "" || len(sp.Classes) == 0 {
			t.Errorf("%s lacks something", id)
		}
		if sp.hostile() && sp.Range == 0 && sp.Area == "" && id != "true-strike" {
			t.Errorf("%s has no range", id)
		}
		if sp.Again != "" && !sp.Conc || sp.Shake && sp.Save == "" || (sp.Kind == "control" || sp.Kind == "ward") && sp.Effect == "" {
			t.Errorf("%s: %+v", id, sp)
		}
	}
}

// Any mix of spells must be playable, also the ones that no hero starts with.
func TestRandomSpellsInFights(t *testing.T) {
	t.Parallel()
	for n := range 320 {
		cls := []string{"bard", "cleric", "druid", "paladin", "ranger", "sorcerer", "warlock", "wizard"}[n%8]
		var party []*Hero
		for range 2 {
			h := hero(t, "tiefling", cls, "soldier", rules.XPFor[[]int{1, 3, 5, 9, 13, 17, 20}[n%7]])
			for _, x := range h.choices() {
				from := slices.Clone(h.offer(x))
				rand.Shuffle(len(from), func(i, j int) { from[i], from[j] = from[j], from[i] })
				if x.ID == "cantrips" {
					h.Cantrips = from[:upTo(x.Pick, h.Level)]
				} else if x.ID == "spells" {
					h.Spells = from[:upTo(x.Pick, h.Level)]
				}
			}
			party = append(party, h)
		}
		g := newGame([]string{"English", Indonesian}[n/2%2], 0, party...)
		g.startFight([]Group{{Monster: []string{"goblin-warrior", "bandit", "wolf"}[n%3], Count: 3}, {Monster: "ogre", Count: 1}})
		for turn := 0; g.Combat != nil && turn < 400; turn++ {
			s, _ := g.Seat(g.Combat.Turn.ID)
			act := press(g, s)
			if _, _, err := g.heroAct(s, act); err != nil {
				t.Fatalf("%s: %+v: %v", cls, act, err)
			}
			sane(t, g)
		}
		if g.Combat != nil {
			t.Errorf("%s: the fight never ends", cls)
			for _, e := range g.Log[len(g.Log)-14:] {
				t.Log(e.Text)
			}
			for _, x := range g.Seats {
				t.Log(x.HP, x.Effects, x.Conc, g.Combat.Spots[x.ID])
			}
			for _, x := range g.Combat.living() {
				t.Log(x.Name, x.HP, x.Effects, g.Combat.Spots[x.ID])
			}
		}
		for _, e := range g.Log {
			if strings.Contains(e.Text, "%!") {
				t.Fatalf("badly formatted: %s", e.Text)
			}
		}
	}
}

func TestShield(t *testing.T) {
	g, s, f := caster(t, "wizard", "ogre", "shield")
	blow, ac := Blow{Name: "Club", Hit: 5, Dmg: "1d4", Type: "bludgeoning", Range: 2, Long: 2}, s.Sheet().AC
	for range 300 {
		s.Slots, g.Combat.Reacted = []int{9, 9}, nil
		g.foeStrike(f, s, blow)
		if s.Effects.has("shield") {
			if s.Sheet().AC != ac+5 || s.Slots[0] != 8 || !slices.Contains(g.Combat.Reacted, s.ID) {
				t.Errorf("AC %d after %d, slots %v", s.Sheet().AC, ac, s.Slots)
			}
			s.Effects.drop("shield")
		} else if s.Slots[0] != 9 {
			t.Fatal("a slot is gone for nothing")
		}
	}
	if !told(g, "just in time") {
		t.Error("never used")
	}
	use(t, g, s, "react:shield")
	for range 100 {
		if g.Combat.Reacted = nil; s.Effects.has("shield") {
			t.Fatal("used although it is off")
		}
		g.foeStrike(f, s, blow)
	}
	use(t, g, s, "react:shield")
	if len(s.Muted) != 0 {
		t.Error("cannot be switched on again")
	}
}

func TestHellishRebuke(t *testing.T) {
	g, s, f := caster(t, "warlock", "ogre", "hellish-rebuke")
	for range 100 {
		if g.foeStrike(f, s, f.monster().Attack); f.HP < 500 {
			break
		}
	}
	if hp := f.HP; hp == 500 || s.Slots[0] != 8 {
		t.Errorf("foe at %d HP, slots %v", hp, s.Slots)
	} else if g.foeStrike(f, s, f.monster().Attack); f.HP != hp {
		t.Error("two reactions in a round")
	}
	// A tiefling of the infernal legacy has it once a day for free.
	h := hero(t, "tiefling", "fighter", "soldier", 900)
	h.Lineage = "infernal"
	if x := NewSeat(h, "x", "P"); x.Free["hellish-rebuke"] != 1 || !x.canCast("hellish-rebuke") {
		t.Error("no legacy")
	}
}

func TestSpellsThatLast(t *testing.T) {
	g, s, f := caster(t, "druid", "ogre", "flaming-sphere")
	cast(t, g, s, Action{Spell: "flaming-sphere"})
	hp, slots := f.HP, s.Slots[1]
	if g.useAbility(s, Action{ID: "again:flaming-sphere"}) == nil {
		t.Error("twice in one turn")
	}
	fresh(g, s)
	if g.board(s).Areas["again:flaming-sphere"] == nil {
		t.Error("nowhere to aim")
	}
	use(t, g, s, "again:flaming-sphere")
	if f.HP >= hp || s.Slots[1] != slots || g.Combat.Turn.Bonus != 0 || g.Combat.Turn.Action != 1 {
		t.Errorf("again: %d HP, slots %v, %+v", f.HP, s.Slots, g.Combat.Turn)
	}
	g.endConc(s)
	if fresh(g, s); g.useAbility(s, Action{ID: "again:flaming-sphere"}) == nil {
		t.Error("still rolling")
	}

	g, s, f = caster(t, "bard", "ogre", "heat-metal")
	if _, err := g.cast(s, Action{Spell: "heat-metal", Target: f.ID}); err == nil || s.Slots[1] != 9 {
		t.Error("heated a foe without metal")
	}
	f.Type = "bandit"
	cast(t, g, s, Action{Spell: "heat-metal", Target: f.ID})
	hp = f.HP
	fresh(g, s)
	if use(t, g, s, "again:heat-metal"); f.HP >= hp || hp >= 500 {
		t.Errorf("%d, then %d HP", hp, f.HP)
	}

	g, s, f = caster(t, "wizard", "ogre", "phantasmal-force")
	curse(t, g, s, f, "phantasmal-force")
	hp = f.HP
	if g.foeTurn(f); f.HP >= hp {
		t.Error("the phantasm does no harm")
	}
	for range 200 {
		g.foeTurn(f)
	}
	if f.Effects.has("haunted") {
		t.Error("the foe never sees through it")
	}
}

func TestCurses(t *testing.T) {
	g, s, f := caster(t, "wizard", "ogre", "hideous-laughter", "blindness", "ray-of-enfeeblement", "ice-knife")
	curse(t, g, s, f, "hideous-laughter")
	hp := s.HP + g.Seats[1].HP
	if g.foeTurn(f); s.HP+g.Seats[1].HP != hp {
		t.Error("a laughing foe attacks")
	}
	f.Effects = nil
	curse(t, g, s, f, "blindness")
	if a, _ := g.aim(s, f, s.Sheet().spell("ice-knife")); a.Adv != 1 {
		t.Error("a blind foe is no easier to hit")
	}
	f.Effects = nil
	curse(t, g, s, f, "ray-of-enfeeblement")
	hp = f.HP
	cast(t, g, s, Action{Spell: "ice-knife", Target: f.ID})
	if !told(g, "The ice bursts") {
		t.Error("no shards")
	}

	g, s, f = caster(t, "cleric", "bandit", "bane")
	second := *f
	second.ID, second.Name = "f2", "Bandit 2"
	g.Combat.Foes = append(g.Combat.Foes, &second)
	g.put("f2", at(5, 4))
	for range 200 {
		if cast(t, g, s, Action{Spell: "bane", Target: f.ID}); f.Effects.has("baned") && second.Effects.has("baned") {
			break
		}
	}
	if !second.Effects.has("baned") {
		t.Error("bane takes only one foe")
	}
	if g.endConc(s); f.Effects.has("baned") {
		t.Error("bane outlives its caster’s concentration")
	}
}

func TestWards(t *testing.T) {
	g, s, f := caster(t, "sorcerer", "ogre", "mirror-image", "invisibility", "misty-step", "enlarge-reduce", "true-strike")
	friend := g.Seats[1]
	cast(t, g, s, Action{Spell: "mirror-image"})
	for range 200 {
		g.foeStrike(f, s, f.monster().Attack)
	}
	if s.Effects.has("mirror") || !told(g, "only a mirror image") {
		t.Error("the images never go")
	}
	cast(t, g, s, Action{Spell: "invisibility"})
	if a, _ := g.aim(s, f, s.Sheet().spell("true-strike")); !s.Effects.has("invisible") || s.Conc != "invisibility" || a.Need == 0 && a.Adv != 0 {
		t.Error("not invisible")
	}
	g.Combat.Spots[f.ID] = at(4, 5)
	cast(t, g, s, Action{Spell: "true-strike", Target: f.ID})
	if s.Effects.has("invisible") {
		t.Error("attacks from thin air for ever")
	}
	to := at(0, 6)
	cast(t, g, s, Action{Spell: "misty-step", At: &to})
	if g.Combat.Spots[s.ID] != to || g.Combat.Turn.Action != 1 {
		t.Error("did not step")
	}
	if to = at(4, 5); g.Combat.Turn != nil {
		fresh(g, s)
		if _, err := g.cast(s, Action{Spell: "misty-step", At: &to}); err == nil {
			t.Error("stepped into a foe")
		}
	}

	g, s, f = caster(t, "cleric", "ogre", "warding-bond", "sanctuary", "spare-the-dying", "prayer-of-healing", "protection-from-poison")
	friend = g.Seats[1]
	if _, err := g.cast(s, Action{Spell: "warding-bond", Target: s.ID}); err == nil {
		t.Error("bound to themselves")
	}
	ac := friend.Sheet().AC
	cast(t, g, s, Action{Spell: "warding-bond", Target: friend.ID})
	a, b := s.HP, friend.HP
	if g.hurtHero(friend, 20, "fire", ""); friend.Sheet().AC != ac+1 || a-s.HP != 10 || b-friend.HP != 10 {
		t.Errorf("the bond: %d and %d", a-s.HP, b-friend.HP)
	}
	g.hurtHero(s, 9999, "fire", "")
	if friend.Effects.has("bond") {
		t.Error("the bond survives its caster")
	}
	s.HP = 100
	cast(t, g, s, Action{Spell: "sanctuary", Target: friend.ID})
	for range 100 {
		g.foeStrike(f, friend, f.monster().Attack)
	}
	if !told(g, "cannot bring itself") {
		t.Error("no sanctuary")
	}
	if _, err := g.cast(s, Action{Spell: "spare-the-dying", Target: friend.ID}); err == nil {
		t.Error("spared the living")
	}
	friend.HP, friend.Saves = 0, [2]int{}
	if cast(t, g, s, Action{Spell: "spare-the-dying", Target: friend.ID}); !friend.stable() {
		t.Error("still dying")
	}
	if _, err := g.cast(s, Action{Spell: "prayer-of-healing"}); err == nil {
		t.Error("prayed ten minutes in a fight")
	}
	g.endFight()
	friend.HP, s.HP = 1, 1
	if _, err := g.cast(s, Action{Spell: "prayer-of-healing"}); err != nil || friend.HP < 3 || s.HP < 3 {
		t.Errorf("a prayer: %v, %d and %d HP", err, s.HP, friend.HP)
	}
	if _, err := g.cast(s, Action{Spell: "prayer-of-healing"}); err == nil {
		t.Error("prayed twice")
	}
}

func TestThorns(t *testing.T) {
	g, s, f := caster(t, "druid", "ogre", "spike-growth", "gust-of-wind", "shillelagh", "barkskin")
	cast(t, g, s, Action{Spell: "spike-growth"})
	if !g.Combat.thorny(at(4, 4)) {
		t.Fatal("no thorns under the ogre")
	}
	if w := g.ways(f.ID, 9, true)[at(4, 3)]; g.Combat.thorny(at(4, 3)) && w.cost != 2 {
		t.Errorf("a thorny square costs %d", w.cost)
	}
	hp := f.HP
	if g.push(f, at(4, 6), 2); hp-f.HP < 4 {
		t.Errorf("pushed through thorns for %d damage", hp-f.HP)
	}
	cast(t, g, s, Action{Spell: "gust-of-wind"})
	if g.Combat.thorny(at(4, 4)) || s.Conc != "gust-of-wind" {
		t.Error("two spells to concentrate on")
	}
	cast(t, g, s, Action{Spell: "shillelagh"})
	if a := s.Sheet().staff(); a == nil || a.Bonus != s.Sheet().SpellMod || a.Dmg != "1d8" {
		t.Errorf("the staff: %+v", a)
	}
	if cast(t, g, s, Action{Spell: "barkskin"}); s.Sheet().AC != 17 {
		t.Errorf("AC %d in bark", s.Sheet().AC)
	}
}

func TestSmiteSpells(t *testing.T) {
	for _, x := range [][3]string{{"paladin", "searing-smite", "burning"}, {"ranger", "ensnaring-strike", "restrained"}} {
		g, s, f := caster(t, x[0], "ogre", x[1])
		if _, err := g.cast(s, Action{Spell: x[1]}); err == nil {
			t.Error("cast without an attack")
		}
		g.Combat.Spots[f.ID] = at(4, 5)
		for range 300 {
			if f.Effects.has(x[2]) {
				break
			}
			s.Slots = []int{9, 9}
			fresh(g, s)
			melee := s.Sheet().melee()
			if err := g.attack(s, Action{Target: f.ID, Weapon: melee.ID, Smite: true, Spell: x[1]}); err != nil {
				t.Fatal(err)
			}
			if paid := s.Slots[0] == 8; paid != (g.Combat.Turn.Bonus == 0) {
				t.Fatalf("slots %v, %+v", s.Slots, g.Combat.Turn)
			}
		}
		hp := f.HP
		if g.foeTurn(f); f.HP >= hp {
			t.Errorf("%s hurts only once", x[1])
		}
	}
}

func TestLevelThreeSpells(t *testing.T) {
	g, s, f := caster(t, "wizard", "ogre", "haste", "slow", "hypnotic-pattern", "fear", "lightning-bolt", "stinking-cloud", "blink", "fly")
	pal := g.Seats[1]
	s.Slots = []int{9, 9, 9}

	ac, steps := pal.Sheet().AC, pal.Sheet().Speed
	cast(t, g, s, Action{Spell: "haste", Target: pal.ID})
	if x := pal.Sheet(); x.AC != ac+2 || x.Speed != 2*steps {
		t.Errorf("hasted: AC %d, %d squares", x.AC, x.Speed)
	}
	g.endConc(s)
	if !pal.Effects.has("weary") {
		t.Error("nobody is tired after Haste")
	}

	curse3 := func(spell string) {
		t.Helper()
		g.Combat.Spots[f.ID], g.Combat.Spots[s.ID], g.Combat.Spots[pal.ID] = at(4, 4), at(4, 6), at(0, 9)
		for range 200 {
			s.Slots = []int{9, 9, 9}
			if cast(t, g, s, Action{Spell: spell}); f.Effects.has(rules.Spells[spell].Effect) {
				return
			}
		}
		t.Fatalf("%s never works", spell)
	}
	curse3("slow")
	if f.ac() != f.monster().AC-2 {
		t.Error("a slow foe is as hard to hit as before")
	}
	curse3("hypnotic-pattern")
	if g.hurtFoe(f, 1, "fire"); f.Effects.has("dazzled") {
		t.Error("pain does not wake the foe")
	}
	curse3("fear")
	was := apart(g.Combat.Spots[f.ID], g.Combat.Spots[s.ID])
	if g.foeTurn(f); apart(g.Combat.Spots[f.ID], g.Combat.Spots[s.ID]) <= was {
		t.Error("a frightened foe stays")
	}
	g.endConc(s)

	g.Combat.Spots[f.ID] = at(4, 1)
	cast(t, g, s, Action{Spell: "lightning-bolt"})
	if f.HP >= 499 {
		t.Error("the bolt does not reach the far side")
	}
	for range 100 {
		if f.HP = 500; told(g, "too sick") {
			break
		}
		g.Combat.Spots[f.ID], s.Slots = at(4, 1), []int{9, 9, 9}
		cast(t, g, s, Action{Spell: "stinking-cloud"})
		g.foeTurn(f)
	}
	if !told(g, "too sick") {
		t.Error("the cloud smells of roses")
	}

	s.Effects.add(Effect{ID: "away"})
	pal.HP = 0
	if hp := s.HP; len(g.prey()) > 0 {
		t.Error("a foe finds a hero who has left the world")
	} else if g.foeTurn(f); s.HP != hp {
		t.Error("a foe hits a hero who has left the world")
	}
}

func TestGuardiansAndRevival(t *testing.T) {
	g, s, f := caster(t, "cleric", "ogre", "spirit-guardians", "revivify", "beacon-of-hope")
	pal := g.Seats[1]
	s.Slots = []int{9, 9, 9}
	cast(t, g, s, Action{Spell: "spirit-guardians"})
	if f.HP == 500 {
		t.Error("the spirits spare a foe next to them")
	}
	hp := f.HP
	if g.guard(s); f.HP != hp {
		t.Error("the spirits strike twice in a turn")
	}
	if g.linger(f); f.HP == hp {
		t.Error("the spirits rest")
	}
	g.Combat.Spots[pal.ID], g.Combat.Spots[s.ID] = at(3, 6), at(4, 6)
	fresh(g, s)
	if _, err := g.cast(s, Action{Spell: "revivify"}); err == nil {
		t.Error("raising the living")
	}
	pal.HP = 0
	g.die(pal)
	if cast(t, g, s, Action{Spell: "revivify"}); pal.Dead || pal.HP != 1 {
		t.Errorf("dead %v, %d HP", pal.Dead, pal.HP)
	}
}

func TestCounterspell(t *testing.T) {
	g, s, f := caster(t, "wizard", "cultist-fanatic", "counterspell")
	for range 100 {
		s.Slots = []int{0, 0, 9}
		f.Breath, g.Combat.Reacted, s.Effects = true, nil, nil
		if g.trick(f, s); told(g, "breaks the spell") {
			return
		}
	}
	t.Error("no spell is ever broken")
}

func TestStrikesOfLevelFive(t *testing.T) {
	g, f := arena(t, "ogre", at(4, 4), []int{at(4, 5)}, hero(t, "human", "monk", "soldier", 6500))
	s := g.Seats[0]
	for range 200 {
		fresh(g, s)
		s.Uses["focus"] = 5
		s.Effects.drop("trick")
		if err := g.useAbility(s, Action{ID: "trick:stun"}); err != nil {
			t.Fatal(err)
		}
		if g.strike(s, f, s.Sheet().Attacks[0]); f.Effects.has("stunned") {
			break
		}
	}
	if !f.Effects.has("stunned") || s.Uses["focus"] != 4 {
		t.Errorf("%v, %d focus left", f.Effects, s.Uses["focus"])
	}
	g, f = arena(t, "ogre", at(4, 4), []int{at(4, 5), at(4, 3)}, hero(t, "human", "rogue", "soldier", 6500), hero(t, "human", "fighter", "soldier", 6500))
	s = g.Seats[0]
	for range 200 {
		fresh(g, s)
		s.Effects.drop("trick")
		if err := g.useAbility(s, Action{ID: "trick:trip"}); err != nil {
			t.Fatal(err)
		}
		if g.strike(s, f, s.Sheet().Attacks[0]); f.Effects.has("prone") {
			return
		}
	}
	t.Error("the rogue never trips anyone")
}
