// Package game holds the rules, the dice and the narrator's tools. It never
// touches the network. Numbers follow the D&D System Reference Document 5.2.1
// (CC-BY-4.0, see README).
package game

import (
	"bytes"
	"cmp"
	_ "embed"
	"encoding/json/v2"
	"fmt"
	"maps"
	"slices"
	"strings"
)

// The one copy of the rules data. The screens are built with the same file.
//
//go:embed rules.json
var rulesJSON []byte

type Lineage struct {
	Name        string         `json:"name"`
	Resist      []string       `json:"resist"`
	Breath      string         `json:"breath"`
	Cantrips    []string       `json:"cantrips"`
	Giant       string         `json:"giant"`
	Feat        string         `json:"feat"`
	Later       map[int]string `json:"later"` // a spell from this level on, free once a day
	ExtraSkills int            `json:"extraSkills"`
	Speed       int            `json:"speed"`
}

type Species struct {
	Name           string             `json:"name"`
	LineageLabel   string             `json:"lineageLabel"`
	Lineages       map[string]Lineage `json:"lineages"`
	Resist         []string           `json:"resist"`
	HPPerLevel     int                `json:"hpPerLevel"`
	ExtraSkills    int                `json:"extraSkills"`
	ExtraSkillFrom []string           `json:"extraSkillFrom"`
	MentalSaves    bool               `json:"mentalSaves"`
	Lucky          bool               `json:"lucky"`
	Inspiration    bool               `json:"inspiration"`
	Relentless     bool               `json:"relentless"`
	Speed          int                `json:"speed"` // 30 when left out. All distances here are in feet.
}

type Background struct {
	Name      string         `json:"name"`
	Abilities []string       `json:"abilities"`
	Skills    []string       `json:"skills"`
	Cantrips  []string       `json:"cantrips"`
	Free      map[string]int `json:"free"`
	CastWith  string         `json:"castWith"`
	Alert     bool           `json:"alert"`
	Savage    bool           `json:"savage"`
	Gold      int            `json:"gold"`
}

type Weapon struct {
	Name      string  `json:"name"`
	Dmg       string  `json:"dmg"`
	Type      string  `json:"type"`
	Finesse   bool    `json:"finesse"`
	Ranged    bool    `json:"ranged"`
	Versatile string  `json:"versatile"` // dice when held with both hands
	Mastery   string  `json:"mastery"`
	Martial   bool    `json:"martial"` // needs more training than a simple weapon
	Light     bool    `json:"light"`
	Heavy     bool    `json:"heavy"`
	Two       bool    `json:"two"`     // needs both hands
	Range     int     `json:"range"`   // for shooting or throwing
	Long      int     `json:"long"`    // with disadvantage
	Reach     bool    `json:"reach"`   // hits two squares away
	Loading   bool    `json:"loading"` // one shot per action
	Cost      float64 `json:"cost"`    // in gold
}

type Armor struct {
	Name   string  `json:"name"`
	Cost   float64 `json:"cost"` // in gold
	Kind   string  `json:"kind"` // light, medium, heavy or shield
	Base   int     `json:"base"`
	MaxDex *int    `json:"maxDex"`
	Str    int     `json:"str"`   // weaker heroes walk slower in it
	Noisy  bool    `json:"noisy"` // disadvantage on Stealth
}

type Class struct {
	Name     string                 `json:"name"`
	HD       int                    `json:"hd"`
	Prime    []string               `json:"prime"`
	Saves    []string               `json:"saves"`
	Pick     int                    `json:"pick"`
	Skills   []string               `json:"skills"`
	Martial  string                 `json:"martial"` // the martial weapons they are trained with: all, light, or finesse, which includes light
	Wears    []string               `json:"wears"`   // the kinds of armor they are trained with
	Weapons  []string               `json:"weapons"` // what they start with, like armor and shield
	Armor    string                 `json:"armor"`
	Shield   bool                   `json:"shield"`
	Items    []string               `json:"items"`
	Gold     int                    `json:"gold"`
	Mastery  bool                   `json:"mastery"`
	Choices  []Choice               `json:"choices"`
	Always   map[int][]string       `json:"always"` // spells that come on top of the prepared ones
	Cast     string                 `json:"cast"`
	Slots    [][]int                `json:"slots"`
	Pact     bool                   `json:"pact"`
	Cantrips int                    `json:"cantrips"`
	Prepared []int                  `json:"prepared"` // spells by level
	Free     map[string]map[int]int `json:"free"`     // spells without a slot each day, by level
	Uses     map[string]map[int]int `json:"uses"`     // of its powers, by level
	Raises   []int                  `json:"raises"`   // the levels with more ability points, see raises
	Features map[int][]string       `json:"features"`
}

// Spell kinds: attack | save | missile | heal | ward | control | mark | story, and
// smite (part of an attack), reaction (happens by itself), step (to another square),
// push, heat, spikes, time, and zone (an area that hurts foes at the start of their turns).
// Up is the extra dice per higher slot. Areas are a cone or a wave from the hero,
// or a ball or cube further away.
type Spell struct {
	Level    int      `json:"level"`
	Name     string   `json:"name"`
	Classes  []string `json:"classes"`
	Kind     string   `json:"kind"`
	Save     string   `json:"save"`
	Dmg      string   `json:"dmg"`
	Type     string   `json:"type"`
	Beams    bool     `json:"beams"`
	Half     bool     `json:"half"`
	Up       string   `json:"up"`
	Rider    string   `json:"rider"`
	Effect   string   `json:"effect"`
	Party    bool     `json:"party"`
	Self     bool     `json:"self"`
	Conc     bool     `json:"conc"`
	Once     bool     `json:"once"`
	Bonus    bool     `json:"bonus"`
	Humanoid bool     `json:"humanoid"`
	Kinds    []string `json:"kinds"` // only for monsters of these kinds
	AddMod   bool     `json:"addMod"`
	Drain    bool     `json:"drain"`
	Rays     int      `json:"rays"`   // attacks, and one more per higher slot
	Ritual   bool     `json:"ritual"` // free outside fights, for ten more minutes
	Again    string   `json:"again"`  // what it costs to use it again while it lasts: action or bonus
	Tick     string   `json:"tick"`   // damage at the start of each turn of the foe
	Shake    bool     `json:"shake"`  // the foe saves again at the end of its turns
	Count    int      `json:"count"`  // foes, and one more per higher slot
	Long     bool     `json:"long"`   // of use outside fights too
	Slow     bool     `json:"slow"`   // takes minutes
	Evoked   bool     `json:"evoked"` // evocation magic of the wizards
	Flat     bool     `json:"flat"`   // heals without the ability of the caster
	Metal    bool     `json:"metal"`  // only for foes with metal on them
	Spares   bool     `json:"spares"` // does not touch friends
	Under    int      `json:"under"`  // works only on foes with this many HP or fewer
	Range    int      `json:"range"`
	Area     string   `json:"area"`
	Size     int      `json:"size"`
}

// hostile spells need a foe.
func (s *Spell) hostile() bool {
	return !slices.Contains([]string{"heal", "ward", "story", "step", "smite", "reaction", "time"}, s.Kind)
}

// more is some dice of the spell with those of a higher slot.
func (s *Spell) more(dice string, up int) string {
	if s.Up != "" {
		dice += strings.Repeat("+"+s.Up, up)
	}
	return dice
}

// Blow is an attack by a monster.
type Blow struct {
	Name     string `json:"name"`
	Hit      int    `json:"hit"`
	Dmg      string `json:"dmg"`
	Type     string `json:"type"`
	Plus     string `json:"plus"`
	PlusType string `json:"plusType"`
	Range    int    `json:"range"` // in feet, and in squares once loaded
	Long     int    `json:"long"`

	Does   string `json:"does"`   // what else a hit does to the hero, see suffer
	DC     int    `json:"dc"`     // to resist that, or to break free
	Held   string `json:"held"`   // the damage to a hero in its grip, whom it also hits more easily
	Sly    string `json:"sly"`    // more damage when it has advantage
	Charge string `json:"charge"` // more damage after a run of four squares, which also knocks the hero down
	Pull   int    `json:"pull"`   // drags the hero closer; feet and squares, as above
	Alone  bool   `json:"alone"`  // takes the whole turn
}

// Trick is a power that a hero resists with a save instead of being hit.
type Trick struct {
	Name  string `json:"name"`
	Save  string `json:"save"`
	DC    int    `json:"dc"`
	Dmg   string `json:"dmg"` // only when the save fails
	Type  string `json:"type"`
	Does  string `json:"does"`
	Range int    `json:"range"`
	Ready int    `json:"ready"` // the d6 roll that brings it back, or 0 for once a fight
	All   bool   `json:"all"`   // everyone hears it
	Conc  bool   `json:"conc"`
	Spell bool   `json:"spell"`
	Quick bool   `json:"quick"` // leaves time for its attacks
}

type Monster struct {
	Name      string   `json:"name"`
	Kind      string   `json:"kind"`
	AC        int      `json:"ac"`
	HP        int      `json:"hp"`
	Abilities [6]int   `json:"abilities"` // in the order of AbilityKeys
	XP        int      `json:"xp"`
	Count     int      `json:"count"` // attacks per turn
	Attack    Blow     `json:"attack"`
	Shot      *Blow    `json:"shot"`   // from a distance
	Speed     int      `json:"speed"`  // 30 when left out
	Pack      bool     `json:"pack"`   // bites better next to a friend
	Nimble    bool     `json:"nimble"` // slips away without a free attack
	Humanoid  bool     `json:"humanoid"`
	Metal     bool     `json:"metal"`     // holds or wears some
	Unnatural bool     `json:"unnatural"` // undead, fiend or fey
	Fortitude bool     `json:"fortitude"`
	Opener    *Blow    `json:"opener"` // comes first, until the hero suffers from it
	Extra     *Blow    `json:"extra"`  // once more each turn
	Extras    int      `json:"extras"` // how often, for more than once
	Defies    int      `json:"defies"` // how often it shrugs off magic that would stop it
	Trick     *Trick   `json:"trick"`
	Fury      string   `json:"fury"`   // attacks better once "own" blood flows, or "theirs"
	Parry     int      `json:"parry"`  // AC against one blow each round
	Regen     int      `json:"regen"`  // HP back each turn, unless acid or fire hurt it
	Warded    bool     `json:"warded"` // resists magic
	Swaps     bool     `json:"swaps"`  // pulls a friend in front of itself
	Immune    []string `json:"immune"`
	Resist    []string `json:"resist"`
	Weak      []string `json:"weak"`
	Breath    *struct {
		Name  string `json:"name"`
		DC    int    `json:"dc"`
		Save  string `json:"save"`
		Dmg   string `json:"dmg"`
		Type  string `json:"type"`
		Area  string `json:"area"`  // a cone when left out
		Size  int    `json:"size"`  // in feet, and in squares once loaded
		Ready int    `json:"ready"` // the d6 roll that brings it back, 5 when left out
		Spell bool   `json:"spell"`
	} `json:"breath"`
}

var AbilityKeys = []string{"str", "dex", "con", "int", "wis", "cha"}

var rules struct {
	Scenes        []string              `json:"SCENES"` // the background pictures
	Abilities     map[string]string     `json:"ABILITIES"`
	StandardArray []int                 `json:"STANDARD_ARRAY"`
	PointCost     map[int]int           `json:"POINT_COST"`
	PointBudget   int                   `json:"POINT_BUDGET"`
	MaxLevel      int                   `json:"MAX_LEVEL"`
	XPFor         []int                 `json:"XP_FOR"` // index = level
	Skills        map[string][2]string  `json:"SKILLS"` // name, ability
	Species       map[string]Species    `json:"SPECIES"`
	Backgrounds   map[string]Background `json:"BACKGROUNDS"`
	Weapons       map[string]Weapon     `json:"WEAPONS"`
	Armor         map[string]Armor      `json:"ARMOR"`
	Classes       map[string]Class      `json:"CLASSES"`
	Options       map[string]Option     `json:"OPTIONS"`
	Spells        map[string]Spell      `json:"SPELLS"`
	Monsters      map[string]Monster    `json:"MONSTERS"`
}

var skillKeys, spellKeys, monsterKeys []string

// later is the spells that came to the game later, from Dancing Lights on.
var later = map[string]bool{}

func init() {
	if err := json.Unmarshal(rulesJSON, &rules); err != nil {
		panic(err)
	}
	for id, m := range rules.Monsters {
		m.Speed = cmp.Or(m.Speed, 30)
		m.Attack.Range = cmp.Or(m.Attack.Range, 5) / 5
		m.Attack.Long = m.Attack.Range
		if m.Shot != nil {
			m.Shot.Range, m.Shot.Long, m.Shot.Pull = m.Shot.Range/5, m.Shot.Long/5, m.Shot.Pull/5
		}
		for _, x := range []*Blow{m.Opener, m.Extra} {
			if x != nil {
				x.Range = cmp.Or(x.Range, 5) / 5
				x.Long = x.Range
			}
		}
		if m.Trick != nil {
			m.Trick.Range /= 5
		}
		if b := m.Breath; b != nil {
			b.Area, b.Size, b.Ready = cmp.Or(b.Area, "cone"), b.Size/5, cmp.Or(b.Ready, 5)
		}
		rules.Monsters[id] = m
	}
	for id, w := range rules.Weapons {
		if id != "unarmed" {
			gearNames[id] = w.Name
		}
	}
	for id, a := range rules.Armor {
		gearNames[id] = a.Name
	}
	skillKeys = slices.Sorted(maps.Keys(rules.Skills))
	spellKeys = slices.Sorted(maps.Keys(rules.Spells))
	for _, id := range spellKeys {
		s := rules.Spells[id]
		for _, cls := range s.Classes {
			list := spellList[cls]
			list[s.Level] = append(list[s.Level], id)
			spellList[cls] = list
		}
	}
	where := func(id string) int { return bytes.Index(rulesJSON, []byte(`"`+id+`": {"level"`)) }
	for _, id := range spellKeys {
		later[id] = where(id) >= where("dancing-lights")
	}
	monsterKeys = slices.Sorted(maps.Keys(rules.Monsters))
	if err := json.Unmarshal(adventuresJSON, &Adventures); err != nil {
		panic(err)
	}
}

// RuleError is a mistake by the player. Its text is safe to show them.
type RuleError string

func (e RuleError) Error() string { return string(e) }

func bad(format string, a ...any) error { return RuleError(fmt.Sprintf(format, a...)) }

type Hero struct {
	ID         string              `json:"id"`
	Name       string              `json:"name"`
	Species    string              `json:"species"`
	Lineage    string              `json:"lineage"`
	Cls        string              `json:"cls"`
	Background string              `json:"background"`
	Base       map[string]int      `json:"base"`
	Bonus      map[string]int      `json:"bonus"`
	ASI        map[string]int      `json:"asi"`
	Skills     []string            `json:"skills"`
	Cantrips   []string            `json:"cantrips"`
	Spells     []string            `json:"spells"`
	Look       int                 `json:"look"`
	Bio        string              `json:"bio"`
	Level      int                 `json:"level"`
	XP         int                 `json:"xp"`
	Gold       int                 `json:"gold"`
	Potions    int                 `json:"potions"`
	Gear       []Gear              `json:"gear"`
	Items      []string            `json:"items"`
	Victories  int                 `json:"victories"`
	Picks      map[string][]string `json:"picks"` // by choice, see choices.go
	Fresh      bool                `json:"fresh"` // reached a new level and has not fought since
}

func (h *Hero) lineage() Lineage { return rules.Species[h.Species].Lineages[h.Lineage] }

func mod(score int) int { return score/2 - 5 }

func signed(n int) string {
	if n < 0 {
		return fmt.Sprintf("−%d", -n)
	}
	return fmt.Sprintf("+%d", n)
}

// cut trims a text and shortens it to n characters.
func cut(s string, n int) string {
	if r := []rune(strings.TrimSpace(s)); len(r) > n {
		return string(r[:n])
	}
	return strings.TrimSpace(s)
}

func clamp(n, lo, hi int) int { return min(hi, max(lo, n)) }

// spellList is the spells of each class by level, in the order of their names.
var spellList = map[string][10][]string{}

func spellsFor(cls string, level int) []string { return slices.Clone(spellList[cls][level]) }

// BuildHero turns untrusted player choices into a new level 1 hero.
func BuildHero(c Hero) (*Hero, error) {
	name := cut(c.Name, 30)
	sp, okSpecies := rules.Species[c.Species]
	cl, okClass := rules.Classes[c.Cls]
	bg, okBackground := rules.Backgrounds[c.Background]
	switch {
	case name == "":
		return nil, bad("Give your hero a name.")
	case !okSpecies:
		return nil, bad("Choose a species.")
	case !okClass:
		return nil, bad("Choose a class.")
	case !okBackground:
		return nil, bad("Choose a background.")
	}
	ln, ok := sp.Lineages[c.Lineage]
	if sp.Lineages == nil {
		c.Lineage = ""
	} else if !ok {
		return nil, bad("Choose your %s.", strings.ToLower(sp.LineageLabel))
	}

	base, bonus := map[string]int{}, map[string]int{}
	var scores, spread []int
	points, buyable := 0, true
	for _, k := range AbilityKeys {
		base[k], bonus[k] = c.Base[k], c.Bonus[k]
		scores = append(scores, base[k])
		cost, ok := rules.PointCost[base[k]]
		points, buyable = points+cost, buyable && ok
		if slices.Contains(bg.Abilities, k) {
			spread = append(spread, bonus[k])
		} else if bonus[k] != 0 {
			spread = nil
			break
		}
	}
	slices.Sort(spread)
	if !slices.Equal(spread, []int{0, 1, 2}) && !slices.Equal(spread, []int{1, 1, 1}) {
		return nil, bad("Place your background bonus: +2 and +1, or +1 three times.")
	}
	slices.SortFunc(scores, func(a, b int) int { return b - a })
	if !slices.Equal(scores, rules.StandardArray) && !(buyable && points <= rules.PointBudget) {
		return nil, bad("Those ability scores go over the point budget.")
	}

	// Class picks must come from the class list; the rest from the species' list.
	extra, notClass, notExtra := sp.ExtraSkills+ln.ExtraSkills, 0, 0
	for i, s := range c.Skills {
		if _, ok := rules.Skills[s]; !ok || slices.Contains(bg.Skills, s) || slices.Contains(c.Skills[:i], s) {
			return nil, bad("Check your skill choices.")
		}
		inClass, inExtra := slices.Contains(cl.Skills, s), sp.ExtraSkillFrom == nil || slices.Contains(sp.ExtraSkillFrom, s)
		if !inClass {
			notClass++
		}
		if !inExtra {
			notExtra++
		}
		if !inClass && !inExtra {
			return nil, bad("Some of those skills are not on your class list.")
		}
	}
	if len(c.Skills) != cl.Pick+extra {
		return nil, bad("Choose %d skills.", cl.Pick+extra)
	}
	if notClass > extra || notExtra > cl.Pick {
		return nil, bad("Some of those skills are not on your class list.")
	}
	if !allowed(c.Cantrips, spellsFor(c.Cls, 0), cl.Cantrips) {
		return nil, bad("Choose %d cantrips.", cl.Cantrips)
	}
	if n := cl.prepared(1); !allowed(c.Spells, spellsFor(c.Cls, 1), n) {
		return nil, bad("Choose %d level 1 spells.", n)
	}
	h := &Hero{
		Name: name, Species: c.Species, Lineage: c.Lineage, Cls: c.Cls, Background: c.Background, Base: base, Bonus: bonus, ASI: map[string]int{},
		Skills: c.Skills, Cantrips: c.Cantrips, Spells: c.Spells, Look: clamp(c.Look, 0, 5), Bio: cut(c.Bio, 600),
		Level: 1, Gold: bg.Gold + cl.Gold, Potions: 2, Items: slices.Clone(cl.Items),
	}
	if cl.Prepared != nil {
		h.Picks = map[string][]string{"spells": h.Spells}
	}
	if cl.Cantrips > 0 {
		h.Picks["cantrips"] = h.Cantrips
	}
	h.Outfit()
	return h, nil
}

func (c *Class) prepared(level int) int {
	if c.Prepared == nil {
		return 0
	}
	return c.Prepared[level]
}

// allowed reports whether picks are n different entries of from.
func allowed(picks, from []string, n int) bool {
	for i, p := range picks {
		if !slices.Contains(from, p) || slices.Contains(picks[:i], p) {
			return false
		}
	}
	return len(picks) == n
}

type Attack struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Hit     int    `json:"hit"`
	Dmg     string `json:"dmg"`
	Bonus   int    `json:"bonus"`
	Ability string `json:"ability"`
	Type    string `json:"type"`
	Ranged  bool   `json:"ranged"`
	Finesse bool   `json:"finesse"`
	Mastery string `json:"mastery"`
	Range   int    `json:"range"` // in squares
	Long    int    `json:"long"`

	spell, drain bool
	unwieldy     bool // too heavy for this hero
	light        bool
	loading      bool
	reach        int                    // in squares, for more than one
	pack         bool                   // better next to a friend, as a wolf
	potent       bool                   // still hurts a little on a miss
	seek         bool                   // rolls again after a miss
	fix          func(v, sides int) int // changes the damage dice
	rider        string
	smite        int
	with         string // a smite spell
	up           int    // the levels of its slot above the spell's own
	metal        bool   // only hits foes with metal on them
}

// Sheet is everything derived from a hero: scores, AC, HP, attacks, slots.
type Sheet struct {
	Prof           int            `json:"prof"`
	Scores         map[string]int `json:"scores"`
	Mods           map[string]int `json:"mods"`
	Skills         map[string]int `json:"skills"`
	Saves          map[string]int `json:"saves"`
	Trained        []string       `json:"trained"`
	HPMax          int            `json:"hpMax"`
	AC             int            `json:"ac"`
	Init           int            `json:"init"`
	Speed          int            `json:"speed"` // in squares
	Attacks        []Attack       `json:"attacks"`
	AttacksPerTurn int            `json:"attacksPerTurn"`
	Cantrips       []string       `json:"cantrips"`
	Spells         []string       `json:"spells"`
	Free           map[string]int `json:"free"`
	Slots          []int          `json:"slots"`
	SpellHit       int            `json:"spellHit"`
	SpellDC        int            `json:"spellDC"`
	SpellMod       int            `json:"spellMod"`
	Savage         bool           `json:"savage"`
	Resist         []string       `json:"resist"`
	Breath         string         `json:"breath"`
	Giant          string         `json:"giant"`
	Features       []string       `json:"features"`
	Kit            []Kit          `json:"kit"` // the hero's gear, in the same order

	fist  Attack
	noisy bool
}

// melee is what a hero hits with when a foe walks away.
func (s *Sheet) melee() Attack {
	for _, a := range s.Attacks {
		if !a.Ranged {
			a.Range, a.Long = 1, 1
			return a
		}
	}
	return s.fist
}

// spell is an attack spell as an attack, without its dice.
func (s *Sheet) spell(id string) Attack {
	sp := rules.Spells[id]
	if id == "true-strike" { // a weapon, but with magic behind it
		a := s.Attacks[0]
		a.Name, a.Hit, a.Bonus = sp.Name, a.Hit+s.SpellMod-s.Mods[a.Ability], a.Bonus+s.SpellMod-s.Mods[a.Ability]
		return a
	}
	return Attack{Name: sp.Name, Hit: s.SpellHit, Type: sp.Type, Ranged: sp.Range > 5, Range: sp.Range / 5, Long: sp.Range / 5, spell: true, rider: sp.Rider, drain: sp.Drain, metal: sp.Metal}
}

func (s *Sheet) knows(spell string) bool {
	return slices.Contains(s.Cantrips, spell) || slices.Contains(s.Spells, spell)
}

func union(lists ...[]string) (out []string) {
	for _, l := range lists {
		for _, x := range l {
			if !slices.Contains(out, x) {
				out = append(out, x)
			}
		}
	}
	return out
}

func NewSheet(h *Hero, effects Effects) *Sheet {
	c, sp, ln, bg := h.class(), rules.Species[h.Species], h.lineage(), rules.Backgrounds[h.Background]
	prof := 2 + (h.Level-1)/4
	s := &Sheet{
		Prof: prof, Scores: map[string]int{}, Mods: map[string]int{}, Skills: map[string]int{}, Saves: map[string]int{}, Free: map[string]int{},
		Trained: h.trained(), Cantrips: union(h.picks("cantrips"), ln.Cantrips, bg.Cantrips), AttacksPerTurn: 1,
		Savage: bg.Savage || ln.Feat == "savage", Resist: union(sp.Resist, ln.Resist), Breath: ln.Breath, Giant: ln.Giant,
	}
	boosts := h.boosts()
	for _, k := range AbilityKeys {
		s.Scores[k] = min(20, h.Base[k]+h.Bonus[k]+boosts[k])
	}
	for _, k := range map[string][]string{"barbarian": {"str", "con"}, "monk": {"dex", "wis"}}[h.Cls] {
		if h.Level >= 20 {
			s.Scores[k] = min(25, s.Scores[k]+4)
		}
	}
	for _, k := range h.picks("boost") {
		s.Scores[k]++
	}
	for _, k := range AbilityKeys {
		s.Mods[k] = mod(s.Scores[k])
	}
	con, form := s.Mods["con"], effects.form()
	if form != nil { // an animal's body, with the hero's mind and hit points
		for i, k := range AbilityKeys[:3] {
			s.Scores[k], s.Mods[k] = form.Abilities[i], mod(form.Abilities[i])
		}
	}
	for _, k := range AbilityKeys {
		s.Saves[k] = s.Mods[k]
		if slices.Contains(c.Saves, k) || h.is("monk", 14) || h.is("rogue", 15) && (k == "wis" || k == "cha") {
			s.Saves[k] += prof
		}
	}
	expert := h.picks("expertise")
	for k, skill := range rules.Skills {
		s.Skills[k] = s.Mods[skill[1]]
		switch {
		case slices.Contains(expert, k):
			s.Skills[k] += prof * 2
		case slices.Contains(s.Trained, k):
			s.Skills[k] += prof
		case h.Cls == "bard" && h.Level >= 2:
			s.Skills[k] += prof / 2
		}
	}
	options := h.options()
	for _, id := range options {
		if kind := upTo(rules.Options[id].Resist, h.Level); kind != "" {
			s.Resist = union(s.Resist, []string{kind})
		}
		for _, k := range rules.Options[id].Wise {
			s.Skills[k] += max(1, s.Mods["wis"])
		}
	}
	s.HPMax = c.HD + con + (h.Level-1)*max(1, c.HD/2+1+con) + sp.HPPerLevel*h.Level
	if h.is("sorcerer", 3) {
		s.HPMax += h.Level
	}

	armor, shield := h.worn()
	dex := s.Mods["dex"]
	s.AC = 10 + dex
	switch {
	case armor != nil:
		s.AC, s.noisy = armor.Base+dex, armor.Noisy
		if armor.MaxDex != nil {
			s.AC = armor.Base + min(dex, *armor.MaxDex)
		}
		if slices.Contains(options, "defense") {
			s.AC++
		}
	case h.Cls == "barbarian":
		s.AC += s.Mods["con"]
	case h.Cls == "monk" && !shield:
		s.AC += s.Mods["wis"]
	case h.is("sorcerer", 3):
		s.AC += s.Mods["cha"]
	}
	if armor == nil && effects.has("magearmor") || slices.Contains(options, "shadows") {
		s.AC = max(s.AC, 13+dex)
	}
	if shield {
		s.AC += 2
	}
	s.outfit(h, options, shield)
	if effects.has("sacred") {
		for i := range s.Attacks {
			if !s.Attacks[i].Ranged {
				s.Attacks[i].Hit += max(1, s.Mods["cha"])
			}
		}
	}

	cast := cmp.Or(c.Cast, bg.CastWith)
	if cast == "" && ln.Cantrips != nil {
		cast = slices.MaxFunc([]string{"int", "wis", "cha"}, func(a, b string) int { return s.Mods[a] - s.Mods[b] })
	}
	if cast != "" {
		s.SpellMod = s.Mods[cast]
		s.SpellHit = s.SpellMod + prof
		s.SpellDC = 8 + s.SpellHit
	}
	s.enchant(h, effects)
	maps.Copy(s.Free, bg.Free)
	for id, n := range c.Free {
		if n := upTo(n, h.Level); n > 0 {
			s.Free[id] = n
		}
	}
	for _, x := range gifts {
		for _, id := range h.picks(x) {
			s.Free[id]++
		}
	}
	s.Spells = h.picks("spells")
	for _, id := range h.given() {
		if rules.Spells[id].Level == 0 {
			s.Cantrips = union(s.Cantrips, []string{id})
		} else {
			s.Spells = union(s.Spells, []string{id})
		}
	}
	for l, id := range ln.Later {
		if h.Level >= l {
			s.Free[id]++
		}
	}
	s.Spells = union(s.Spells, slices.Sorted(maps.Keys(s.Free)))
	if c.Slots != nil {
		s.Slots = slices.Clone(c.Slots[h.Level])
	}
	s.Init = dex
	if bg.Alert || ln.Feat == "alert" {
		s.Init += prof
	}
	for l := 1; l <= h.Level; l++ {
		s.Features = append(s.Features, c.Features[l]...)
	}
	s.Speed = cmp.Or(ln.Speed, sp.Speed, 30) / 5
	if slices.Contains(s.Features, "Unarmored Movement") && armor == nil && !shield {
		s.Speed += upTo(map[int]int{2: 2, 6: 3, 10: 4, 14: 5, 18: 6}, h.Level)
	}
	if slices.Contains(s.Features, "Fast Movement") || slices.Contains(s.Features, "Roving") {
		s.Speed += 2
	}
	if armor != nil && s.Scores["str"] < armor.Str {
		s.Speed -= 2
	}
	for i, more := range [][]string{{"Extra Attack", "thirsting"}, {"Two Extra Attacks", "devouring"}, {"Three Extra Attacks"}} {
		if slices.ContainsFunc(more, func(x string) bool { return slices.Contains(s.Features, x) || slices.Contains(options, x) }) {
			s.AttacksPerTurn = 2 + i
		}
	}
	if form != nil {
		a := form.Attack
		s.fist = Attack{ID: "form", Name: a.Name, Hit: a.Hit, Dmg: a.Dmg, Ability: "str", Type: a.Type, Mastery: "", Range: 1, Long: 1, pack: form.Pack}
		s.AC, s.Speed, s.Attacks, s.AttacksPerTurn = form.AC, form.Speed/5, []Attack{s.fist}, max(1, form.Count)
		if s.Breath = ""; !h.is("druid", 18) { // Beast Spells
			s.Cantrips, s.Spells = nil, nil
		}
	}
	if x := effects.find("drained"); x != nil {
		s.HPMax = max(1, s.HPMax-x.N)
	}
	if effects.has("longstrider") {
		s.Speed += 2
	}
	if effects.has("jumping") {
		s.Speed += 4
	}
	if effects.has("flying") {
		s.Speed = max(s.Speed, 12)
	}
	if effects.has("hasted") {
		s.Speed, s.AC = 2*s.Speed, s.AC+2
	}
	if effects.has("stoneskin") {
		s.Resist = union(s.Resist, []string{"bludgeoning", "piercing", "slashing"})
	}
	if effects.has("fireshield") {
		s.Resist = union(s.Resist, []string{"cold", "fire"})
	}
	if effects.has("lifeward") {
		s.Resist = union(s.Resist, []string{"necrotic"})
	}
	if effects.has("energyward") {
		s.Resist = union(s.Resist, []string{"acid", "cold", "fire", "lightning", "thunder"})
	}
	if effects.has("antidote") {
		s.Resist = union(s.Resist, []string{"poison"})
	}
	if x := effects.find("grove"); x != nil {
		s.Resist = union(s.Resist, []string{x.Spell})
	}
	for _, id := range []string{"faith", "grove", "covered"} {
		if effects.has(id) {
			s.AC += 2
		}
	}
	if effects.has("bond") {
		s.AC++
		for k := range s.Saves {
			s.Saves[k]++
		}
	}
	if effects.has("barkskin") {
		s.AC = max(s.AC, 17)
	}
	if effects.has("shield") {
		s.AC += 5
	}
	return s
}

// staff is the staff that Shillelagh works on.
func (s *Sheet) staff() *Attack {
	if i := slices.IndexFunc(s.Attacks, func(a Attack) bool { return a.ID == "quarterstaff" || a.ID == "club" }); i >= 0 {
		return &s.Attacks[i]
	}
	return nil
}

// enchant puts spells on the weapons.
func (s *Sheet) enchant(h *Hero, effects Effects) {
	if a := s.staff(); a != nil && effects.has("shillelagh") {
		if better := s.SpellMod - s.Mods[a.Ability]; better > 0 {
			a.Hit, a.Bonus = a.Hit+better, a.Bonus+better
		}
		a.Dmg = upTo(map[int]string{1: "1d8", 5: "1d10", 11: "1d12", 17: "2d6"}, h.Level)
	}
	if x := effects.find("magicweapon"); x != nil {
		for i := range s.Attacks {
			if a := &s.Attacks[i]; a.ID != "unarmed" {
				a.Hit, a.Bonus = a.Hit+1+min(1, x.N), a.Bonus+1+min(1, x.N)
			}
		}
	}
	if x := effects.find("flameblade"); x != nil {
		sp := rules.Spells["flame-blade"]
		s.Attacks = append(s.Attacks, Attack{ID: "flameblade", Name: sp.Name, Hit: s.SpellHit, Dmg: sp.more(sp.Dmg, x.N), Bonus: s.SpellMod, Ability: h.class().Cast, Type: sp.Type, Range: 1, Long: 1, spell: true})
	}
}

type levelUp struct {
	level int
	got   []string
}

// gainXP adds XP, applies level-ups and returns what changed.
func (h *Hero) gainXP(xp int) (news []levelUp) {
	c := rules.Classes[h.Cls]
	h.XP += max(0, xp)
	for h.Level < rules.MaxLevel && h.XP >= rules.XPFor[h.Level+1] {
		knew := h.magic()
		h.Level++
		h.Fresh = true
		h.learn()
		got := slices.Clone(c.Features[h.Level])
		if slices.Contains(h.class().raises(), h.Level) {
			got = append(got, "+2 "+rules.Abilities[c.Prime[0]])
		}
		for _, id := range h.magic() {
			if !slices.Contains(knew, id) {
				got = append(got, rules.Spells[id].Name)
			}
		}
		news = append(news, levelUp{h.Level, got})
	}
	return news
}

func (h *Hero) magic() []string {
	s := NewSheet(h, nil)
	return slices.Concat(s.Cantrips, s.Spells)
}

func (h *Hero) describe() string {
	name := rules.Species[h.Species].Name
	switch h.Species {
	case "elf", "gnome":
		name = h.lineage().Name
	case "dragonborn": // the narrator needs the colour of the scales
		name = h.lineage().Name + " " + name
	}
	return name + " " + strings.ToLower(rules.Classes[h.Cls].Name)
}
