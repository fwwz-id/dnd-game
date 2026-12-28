package game

import (
	"encoding/json/v2"
	"maps"
	"slices"
	"strings"
	"testing"
)

func TestEveryClassHasItsPowers(t *testing.T) {
	for cls, c := range rules.Classes {
		for xp, level := range map[int]int{0: 1, 300: 2, 900: 3, 2700: 4, 6500: 5} {
			h := hero(t, "human", cls, "soldier", xp)
			if s := NewSheet(h, nil); c.Prepared != nil && len(h.picks("spells")) != c.Prepared[level] || len(slices.Compact(slices.Sorted(slices.Values(s.Spells)))) != len(s.Spells) {
				t.Errorf("%s %d knows %v", cls, level, s.Spells)
			}
			for _, d := range h.Decisions(true) {
				if len(d.Got) != d.N || !allowed(d.Got, d.From, d.N) {
					t.Errorf("%s %d: %s has %v of %v, want %d", cls, level, d.ID, d.Got, d.From, d.N)
				}
			}
		}
	}
	for id, o := range rules.Options {
		for _, spells := range append(slices.Collect(maps.Values(o.Always)), o.AtWill) {
			for _, s := range spells {
				if rules.Spells[s].Name == "" {
					t.Errorf("%s gives the unknown spell %s", id, s)
				}
			}
		}
	}
	for cls, c := range rules.Classes {
		for _, x := range c.Choices {
			for _, id := range x.From {
				if rules.Options[id].Name == "" && rules.Skills[id][0] == "" && rules.Monsters[id].Name == "" && rules.Spells[id].Name == "" {
					t.Errorf("%s offers the unknown %s", cls, id)
				}
			}
		}
		for _, spells := range c.Always {
			for _, s := range spells {
				if rules.Spells[s].Name == "" {
					t.Errorf("%s gives the unknown spell %s", cls, s)
				}
			}
		}
	}
}

func TestChoosing(t *testing.T) {
	h := hero(t, "human", "fighter", "soldier", 0)
	if err := h.Choose("style", []string{"archery"}, false); err != nil || NewSheet(h, nil).AC != 16 {
		t.Errorf("a first choice: %v", err)
	}
	for _, picks := range [][]string{{"defense"}, {"archery", "defense"}, {"blessed"}, nil} {
		if h.Choose("style", picks, true) == nil {
			t.Errorf("chose %v without a new level", picks)
		}
	}
	h.gainXP(300)
	if err := h.Choose("style", []string{"defense"}, false); err != nil || NewSheet(h, nil).AC != 17 {
		t.Errorf("a new level: %v", err)
	}

	h = hero(t, "elf", "cleric", "sage", 0)
	picks := []string{"bless", "command", "healing-word", "inflict-wounds"}
	if err := h.Choose("spells", picks, true); err != nil {
		t.Fatal(err)
	}
	if h.Choose("spells", []string{"command", "healing-word", "inflict-wounds", "guiding-bolt"}, false) == nil {
		t.Error("new spells without sleep")
	}
	h.gainXP(900)
	s := NewSheet(h, nil)
	for _, id := range append(picks, "aid", "cure-wounds") {
		if !s.knows(id) {
			t.Errorf("%s is gone at level 3: %v", id, s.Spells)
		}
	}
	if h.Choose("order", []string{"thaumaturge"}, false) != nil || len(NewSheet(h, nil).Cantrips) != len(s.Cantrips)+1 {
		t.Error("a thaumaturge learns no cantrip")
	}
	if h.Choose("order", []string{"protector"}, true) == nil {
		t.Error("changed a choice that is for good")
	}

	g := newGame("English", 0, h)
	g.Seats[0].HP = 500 // the ogre may go first
	g.startFight([]Group{{Monster: "ogre", Count: 1}})
	if h.Fresh || g.Seats[0].Rested || play(g, g.Seats[0], Action{Type: "choose", ID: "spells", Picks: picks}, nil) == nil {
		t.Error("chose spells in the middle of a fight")
	}
}

// Heroes and games saved before there were choices must play on as they were.
func TestHeroesFromBeforeChoicesLoad(t *testing.T) {
	old := `{"name":"Mira","species":"elf","lineage":"high","cls":"wizard","background":"sage","base":{"str":8,"dex":13,"con":14,"int":15,"wis":12,"cha":10},"bonus":{"int":2,"con":1},"asi":{},"skills":["insight","investigation","perception"],"cantrips":["fire-bolt","light","mage-hand"],"spells":["burning-hands","mage-armor","magic-missile","sleep","shatter"],"level":2,"xp":600,"gold":7}`
	var h Hero
	if err := json.Unmarshal([]byte(old), &h); err != nil {
		t.Fatal(err)
	}
	h.Outfit()
	for _, id := range []string{"burning-hands", "mage-armor", "magic-missile", "sleep", "fire-bolt", "mage-hand"} {
		if !NewSheet(&h, nil).knows(id) {
			t.Errorf("%s is gone", id)
		}
	}
	g := newGame("English", 0, hero(t, "human", "druid", "sage", 300), hero(t, "human", "paladin", "sage", 900))
	for _, s := range g.Seats {
		s.Uses = map[string]int{"layonhands": 3}
	}
	saved, _ := json.Marshal(g.Game)
	var back Game
	if err := json.Unmarshal(saved, &back); err != nil {
		t.Fatal(err)
	}
	if err := back.Loaded(saved); err != nil {
		t.Fatal(err)
	}
	if a, b := back.Everyone()[0].Uses, back.Everyone()[1].Uses; a["wild"] != 2 || a["dice"] != 2 || b["channel"] != 2 || b["layonhands"] != 3 {
		t.Errorf("the new powers are missing: %v %v", a, b)
	}
}

// ready gives a hero a full turn next to a tough foe.
func ready(t *testing.T, cls string, xp int, monster string) (*Party, *Seat, *Foe) {
	t.Helper()
	g, f := arena(t, monster, at(3, 4), []int{at(3, 5)}, hero(t, "human", cls, "soldier", xp))
	f.HP, f.Max = 5000, 5000
	s := g.Seats[0]
	g.Combat.Turn = &Turn{ID: s.ID, Action: 1, Bonus: 1, Steps: 6}
	return g, s, f
}

func use(t *testing.T, g *Party, s *Seat, id string) {
	t.Helper()
	if err := g.useAbility(s, Action{ID: id}); err != nil {
		t.Errorf("%s: %v", id, err)
	}
}

func TestWildShape(t *testing.T) {
	g, s, _ := ready(t, "druid", 900, "ogre")
	hp := s.Sheet().HPMax
	use(t, g, s, "form:wolf")
	sh := s.Sheet()
	if sh.AC != 12 || sh.Speed != 8 || sh.Attacks[0].Name != "Bite" || sh.HPMax != hp || s.Temp != 3 || s.Uses["wild"] != 1 || g.Combat.Turn.Steps != 8 {
		t.Errorf("a wolf: %+v, temp %d, steps %d", sh, s.Temp, g.Combat.Turn.Steps)
	}
	if _, err := g.cast(s, Action{Spell: s.Hero.picks("spells")[0]}); err == nil {
		t.Error("a wolf casts a spell")
	}
	g.View("p0")
	if !strings.Contains(heroLine(s), "Wolf") {
		t.Error("the narrator does not know about the wolf")
	}
	g.hurtHero(s, 503, "fire", "")
	if s.Effects.has("form") {
		t.Error("still a wolf while unconscious")
	}
}

func TestTwoWeapons(t *testing.T) {
	g, s, f := ready(t, "ranger", 0, "ogre")
	if spare, _ := g.offhand(s); spare != nil {
		t.Error("a second strike before the first")
	}
	g.attack(s, Action{Weapon: "shortsword", Target: f.ID})
	spare, nick := g.offhand(s)
	if spare == nil || spare.ID != "scimitar" || !nick || spare.Bonus != 0 {
		t.Fatalf("%+v, nick %v", spare, nick)
	}
	use(t, g, s, "offhand")
	if g.Combat.Turn.Bonus != 1 || g.useAbility(s, Action{ID: "offhand"}) == nil {
		t.Error("nick costs a bonus action, or works twice")
	}
	s.Hero.Picks = map[string][]string{"style": {"twoweapon"}}
	s.Hero.gainXP(300)
	g.Combat.Turn = &Turn{ID: s.ID, Light: "shortsword"}
	if spare, _ = g.offhand(s); spare.Bonus < 1 {
		t.Error("the fighting style adds nothing")
	}
}

func TestMasteriesThatMoveFoes(t *testing.T) {
	g, s, f := ready(t, "warlock", 300, "ogre")
	g.push(f, g.Combat.Spots[s.ID], 2)
	if n := apart(g.Combat.Spots[s.ID], g.Combat.Spots[f.ID]); n < 2 || n > 3 {
		t.Errorf("pushed to %d squares", n)
	}
	if a := g.Seats[0].Hero; !a.has("agonizing") || !a.has("shadows") || a.has("mask") {
		t.Errorf("invocations: %v", a.options())
	}
}

func TestTurnUndead(t *testing.T) {
	g, s, f := ready(t, "cleric", 300, "zombie")
	for range 200 {
		if f.Effects.has("turned") {
			break
		}
		s.Uses["spark"], g.Combat.Turn.Action = 2, 1
		use(t, g, s, "turn")
	}
	hp := s.HP
	if g.foeTurn(f); s.HP != hp || !f.Effects.has("turned") || apart(g.Combat.Spots[s.ID], g.Combat.Spots[f.ID]) < 2 {
		t.Error("a turned zombie does not run")
	}
	if g.hurtFoe(f, 1, "fire"); f.Effects.has("turned") {
		t.Error("damage does not end it")
	}
	g, s, _ = ready(t, "cleric", 300, "ogre")
	if g.useAbility(s, Action{ID: "turn"}) == nil {
		t.Error("turned an ogre")
	}
}

func TestMetamagic(t *testing.T) {
	g, s, f := ready(t, "sorcerer", 900, "ogre")
	use(t, g, s, "meta:quickened")
	if _, err := g.cast(s, Action{Spell: "scorching-ray", Target: f.ID}); err == nil {
		t.Error("a sorcerer casts what they do not know")
	}
	if _, err := g.cast(s, Action{Spell: "chromatic-orb", Target: f.ID}); err != nil || g.Combat.Turn.Action != 1 || g.Combat.Turn.Bonus != 0 || s.Uses["points"] != 1 || s.metas() != nil {
		t.Errorf("quickened: %v, %+v, %d points", err, g.Combat.Turn, s.Uses["points"])
	}
	use(t, g, s, "melt")
	if s.Uses["points"] != 2 {
		t.Errorf("%d points", s.Uses["points"])
	}
}

func TestSmallRules(t *testing.T) {
	// Out cold and stable: no more death saves.
	g, s, _ := ready(t, "fighter", 900, "ogre")
	s.HP, s.Saves = 0, [2]int{3, 0}
	if !s.stable() || s.HP != 0 {
		t.Error("not stable")
	}
	if g.hurtHero(s, 5, "fire", ""); s.stable() || s.Saves[1] != 1 {
		t.Error("a hit does not matter to the dying")
	}
	// Hit dice run out.
	g.Combat, s.Saves = nil, [2]int{}
	for range 3 {
		s.HP = 1
		g.rest(false)
	}
	if s.Uses["dice"] != 0 {
		t.Errorf("%d hit dice left", s.Uses["dice"])
	}
	if g.rest(true); s.Uses["dice"] != 3 {
		t.Error("sleep gives no hit dice back")
	}
	// Rituals cost time, not magic.
	g = newGame("English", 0, hero(t, "human", "druid", "sage", 0))
	s = g.Seats[0]
	slots, at := s.Slots[0], g.At
	if err := g.spendSpell(s, "speak-with-animals"); err != nil || s.Slots[0] != slots || g.At != at+10 {
		t.Errorf("a ritual: %v, %d slots, %d minutes", err, s.Slots[0], g.At-at)
	}
	// A barbarian's frenzy and a monk's hands.
	g, s, f := ready(t, "barbarian", 900, "ogre")
	use(t, g, s, "rage")
	use(t, g, s, "reckless")
	for range 100 {
		g.Combat.Turn.Did = nil
		g.strike(s, f, s.Sheet().Attacks[0])
	}
	if !slices.ContainsFunc(g.Log, func(e *Entry) bool { return strings.Contains(e.Text, "frenzy") }) {
		t.Error("no frenzy")
	}
	g, s, f = ready(t, "monk", 900, "ogre")
	for range 100 {
		s.HP, g.Combat.Reacted = s.maxHP(), nil
		g.foeStrike(f, s, f.monster().Attack)
	}
	if !slices.ContainsFunc(g.Log, func(e *Entry) bool { return strings.Contains(e.Text, "deflects") }) {
		t.Error("a monk never deflects")
	}
}
