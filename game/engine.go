package game

import (
	"cmp"
	"fmt"
	"maps"
	"math/rand/v2"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

// The engine: dice, turns, spells, monsters. The AI narrates what the engine
// decides; it never decides a die roll itself.

type Effect struct {
	ID   string `json:"id"`
	Src  string `json:"src,omitzero"` // who keeps it going
	Conc bool   `json:"conc,omitzero"`
	Once bool   `json:"once,omitzero"`
	DC   int    `json:"dc,omitzero"`

	Spell string `json:"spell,omitzero"` // where it comes from
	N     int    `json:"n,omitzero"`     // levels of the slot above the spell's own, or how many images or turns are left
	Save  string `json:"save,omitzero"`  // against it, at the end of the foe's turns
}

type Effects []Effect

func (e Effects) has(ids ...string) bool {
	return slices.ContainsFunc(e, func(x Effect) bool { return slices.Contains(ids, x.ID) })
}

func (e *Effects) add(x Effect) { *e = append(*e, x) }

func (e *Effects) drop(ids ...string) {
	*e = slices.DeleteFunc(*e, func(x Effect) bool { return slices.Contains(ids, x.ID) })
}

var helpless = []string{"stunned", "paralyzed", "asleep", "petrified"}

// idle foes do nothing. The turned ones can still defend themselves.
var idle = append([]string{"turned", "laughing", "lured", "dazzled", "weary", "banished"}, helpless...)

func (e Effects) find(id string) *Effect {
	if i := slices.IndexFunc(e, func(x Effect) bool { return x.ID == id }); i >= 0 {
		return &e[i]
	}
	return nil
}

// form is the animal whose shape a druid has taken.
func (e Effects) form() *Monster {
	if x := e.find("form"); x != nil {
		m := rules.Monsters[x.Src]
		return &m
	}
	return nil
}

// Seat is a player and their hero inside one game.
type Seat struct {
	ID          string         `json:"id"`
	Player      string         `json:"player"`
	Hero        *Hero          `json:"hero"`
	HP          int            `json:"hp"`
	Temp        int            `json:"temp"`
	Slots       []int          `json:"slots"`
	Free        map[string]int `json:"free"`
	Uses        map[string]int `json:"uses"`
	Effects     Effects        `json:"effects"`
	Conc        string         `json:"conc"`
	Up          int            `json:"up"`    // the levels of its slot above the spell's own
	Muted       []string       `json:"muted"` // reactions that the player switched off
	Saves       [2]int         `json:"saves"` // death saves: good, bad
	Dead        bool           `json:"dead"`
	Inspiration bool           `json:"inspiration"`
	Armed       bool           `json:"armed"`    // will use Heroic Inspiration on the next roll
	Inspired    bool           `json:"inspired"` // holds a bardic die
	Muse        int            `json:"muse"`     // the size of that die
	Rested      bool           `json:"rested"`   // slept and has not fought since
	Manual      bool           `json:"manual"`   // taps to roll their own dice
	Wary        bool           `json:"wary"`     // caught a friend stealing, and watches their things until they sleep
}

type Foe struct {
	ID      string  `json:"id"`
	Type    string  `json:"type"`
	Name    string  `json:"name"`
	HP      int     `json:"hp"`
	Max     int     `json:"max"`
	Effects Effects `json:"effects"`
	Breath  bool    `json:"breath"` // has its breath or trick ready
	Fled    bool    `json:"fled"`
	Far     bool    `json:"far"`             // likes to shoot from a distance
	Defies  int     `json:"defies,omitzero"` // how often it can still shrug off magic

	run int // squares it has just walked
}

func (f *Foe) alive() bool       { return f.HP > 0 && !f.Fled }
func (f *Foe) monster() *Monster { m := rules.Monsters[f.Type]; return &m }

// Turn is what the acting hero has left.
type Turn struct {
	ID      string   `json:"id"`
	Action  int      `json:"action"`
	Bonus   int      `json:"bonus"`
	Attacks int      `json:"attacks"`
	Sneak   bool     `json:"sneak"`
	Cast    bool     `json:"cast"`
	Savage  bool     `json:"savage"`
	Giant   bool     `json:"giant"`
	Steps   int      `json:"steps"` // squares left to walk
	Free    bool     `json:"free"`  // walks away without being hit
	Light   string   `json:"light"` // the light weapon they attacked with
	Walked  bool     `json:"walked"`
	Surged  bool     `json:"surged"`          // on their extra action, which is not for magic
	Did     []string `json:"did"`             // what works only once a turn
	Handed  bool     `json:"handed"`          // has handed something over, which is free once a turn
	Frozen  int      `json:"frozen,omitzero"` // turns to come while time stands still
}

// once reports true the first time in a turn.
func (t *Turn) once(what string) bool {
	if slices.Contains(t.Did, what) {
		return false
	}
	t.Did = append(t.Did, what)
	return true
}

type Order struct {
	ID   string `json:"id"`
	Hero bool   `json:"hero"`
	Init int    `json:"init"`
	Once bool   `json:"once,omitzero"` // a second turn, in the first round only
}

type Combat struct {
	Foes    []*Foe           `json:"foes"`
	Order   []Order          `json:"order"`
	At      int              `json:"at"`
	Round   int              `json:"round"`
	Turn    *Turn            `json:"turn"`
	Scene   string           `json:"scene"`
	Map     []string         `json:"map"`     // the board, see grid.go
	Spots   map[string]int   `json:"spots"`   // where everyone stands
	Reacted []string         `json:"reacted"` // who has used their free attack this round
	Spikes  map[string][]int `json:"spikes"`  // squares full of thorns, by who keeps them there
	Fields  []Field          `json:"fields"`
}

// Field is squares full of magic that hurts foes.
type Field struct {
	By    string `json:"by"`
	Spell string `json:"spell"`
	Cells []int  `json:"cells"`
	Up    int    `json:"up"`
}

func (c *Combat) living() (foes []*Foe) {
	for _, f := range c.Foes {
		if f.alive() {
			foes = append(foes, f)
		}
	}
	return foes
}

// Entry is one line of the story log. T is event, roll, say, narration or error.
type Entry struct {
	ID    int      `json:"id"`
	T     string   `json:"t"`
	Text  string   `json:"text"`
	Who   string   `json:"who,omitzero"`
	Tone  string   `json:"tone,omitzero"`
	With  string   `json:"with,omitzero"`  // the skill or thing it is about. The screens translate it, also inside the text
	Fresh bool     `json:"fresh,omitzero"` // the narrator has not told it yet
	For   []string `json:"for,omitempty"`  // the players who were there; empty means everyone
	*Roll
}

type Roll struct {
	Label  string `json:"label"`
	Why    string `json:"why"`
	Rolls  []int  `json:"rolls"`
	Pick   int    `json:"pick"`
	Bonus  int    `json:"bonus"`
	Total  int    `json:"total"`
	DC     int    `json:"dc"`
	OK     bool   `json:"ok"`
	Adv    int    `json:"adv"`
	Attack bool   `json:"attack"`
	Crit   bool   `json:"crit"`
	Dmg    int    `json:"dmg"`
}

// Waiting is a roll that the game holds until its player taps the die.
type Waiting struct {
	ID    string `json:"id"` // of the seat
	Label string `json:"label"`
	Why   string `json:"why"`
	Bonus int    `json:"bonus"`
	Adv   int    `json:"adv"`
	DC    int    `json:"dc,omitzero"` // left out of attacks, so the foe's armour stays a secret
}

const Indonesian = "Bahasa Indonesia"

// Game is the world that everyone shares, wherever they are.
type Game struct {
	Code      string     `json:"code"`
	Title     string     `json:"title"`
	Adventure *Adventure `json:"adventure"`
	Lang      string     `json:"lang"`
	Parties   []*Party   `json:"parties"`
	Cleared   []string   `json:"cleared"`
	Done      []string   `json:"done"`
	Notes     []string   `json:"notes"`
	Log       []*Entry   `json:"log"`
	Seq       int        `json:"seq"`
	Status    string     `json:"status"` // playing, won or lost
	Epilogue  string     `json:"epilogue"`
	Updated   int64      `json:"updated"` // milliseconds
}

func NewGame(code string, a *Adventure, lang string, seat *Seat) *Game {
	start := a.Places[0].ID
	g := &Game{Code: code, Title: a.Title, Adventure: a, Lang: lang, Status: "playing", Updated: time.Now().UnixMilli()}
	g.Parties = []*Party{{Game: g, Seats: []*Seat{seat}, Place: start, Seen: []string{start}, At: morning}}
	return g
}

func NewSeat(h *Hero, id, player string) *Seat {
	s := &Seat{ID: id, Player: player, Hero: h, Inspiration: rules.Species[h.Species].Inspiration}
	s.restore()
	return s
}

// restore gives everything back, as after a long rest.
func (s *Seat) restore() {
	s.Effects, s.Conc, s.Saves, s.Dead, s.Wary = nil, "", [2]int{}, false, false
	sh := s.Sheet()
	s.Rested = true
	s.HP, s.Slots, s.Free, s.Uses = sh.HPMax, slices.Clone(sh.Slots), maps.Clone(sh.Free), freshUses(s.Hero, sh)
}

func freshUses(h *Hero, s *Sheet) map[string]int {
	u := map[string]int{"dice": h.Level} // hit dice, for short rests
	for id, n := range rules.Classes[h.Cls].Uses {
		if n := upTo(n, h.Level); n > 0 {
			u[id] = n
		}
	}
	wis := max(1, s.Mods["wis"])
	switch {
	case h.Cls == "bard":
		u["inspire"] = max(1, s.Mods["cha"])
	case h.Cls == "paladin":
		u["layonhands"] = 5 * h.Level
	case h.is("sorcerer", 2):
		u["points"] = h.Level
	case h.is("warlock", 6):
		u["luck"] = max(1, s.Mods["cha"])
	case h.is("ranger", 10):
		if u["tireless"] = wis; h.Level >= 14 {
			u["veil"] = wis
		}
	case h.is("monk", 2):
		if u["focus"] = h.Level; h.Level >= 6 {
			u["whole"] = wis
		}
	}
	if h.has("fate") {
		u["fate"] = 1
	}
	if s.Breath != "" {
		u["breath"] = s.Prof
	}
	if s.Giant != "" {
		u["giant"] = s.Prof
	}
	if rules.Species[h.Species].Relentless {
		u["relentless"] = 1
		u["rush"] = s.Prof
	}
	return u
}

func (s *Seat) Sheet() *Sheet { return NewSheet(s.Hero, s.Effects) }

func (s *Seat) maxHP() int {
	n := s.Sheet().HPMax
	if s.Effects.has("aid") {
		n += 5
	}
	if x := s.Effects.find("feast"); x != nil {
		n += x.N
	}
	return n
}

func (g *Party) Seat(id string) (*Seat, error) {
	for _, s := range g.Seats {
		if s.ID == id {
			return s, nil
		}
	}
	return nil, bad("You are not in this game.")
}

func (g *Game) place(id string) *Place { return g.Adventure.place(id) }

func (g *Party) standing() (up []*Seat) {
	for _, s := range g.Seats {
		if s.HP > 0 && !s.Dead {
			up = append(up, s)
		}
	}
	return up
}

// Acting is the hero whose turn it is. Outside fights it is nil when there is nobody to take turns with.
func (g *Party) Acting() *Seat {
	id, among := g.Next, g.Seats
	if c := g.Combat; c != nil {
		if c.Turn == nil {
			return nil
		}
		id = c.Turn.ID
	} else if among = g.standing(); len(among) < 2 || g.Status != "playing" {
		return nil
	}
	// A hero who left or fell since then makes way for the first one standing.
	return among[max(0, slices.IndexFunc(among, func(s *Seat) bool { return s.ID == id }))]
}

func (g *Party) isTurn(s *Seat) bool {
	now := g.Acting()
	return now == s || now == nil && g.Combat == nil
}

// pass gives the turn to the next hero, outside fights.
func (g *Party) pass() {
	if now := g.Acting(); now != nil && g.Combat == nil {
		up := g.standing()
		g.Next = up[(slices.Index(up, now)+1)%len(up)].ID
	}
}

/* ---------- the log ---------- */

func (g *Game) log(e Entry) *Entry {
	g.Seq++
	e.ID = g.Seq
	g.Log = append(g.Log, &e)
	if n := len(g.Log) - 240; n > 0 {
		g.Log = slices.Delete(g.Log, 0, n)
	}
	return &e
}

// tr picks the wording for the game's language. Both versions get the same values.
func (g *Game) tr(en, id string, a ...any) string {
	if g.Lang == Indonesian {
		en = id
	}
	return fmt.Sprintf(en, a...)
}

func (g *Party) event(tone, en, id string, a ...any) {
	g.log(Entry{T: "event", Tone: tone, Fresh: true, Text: g.tr(en, id, a...)})
}

// announce is an event that every party hears of.
func (g *Game) announce(tone, en, id string, a ...any) {
	g.log(Entry{T: "event", Tone: tone, Fresh: true, Text: g.tr(en, id, a...)})
}

/* ---------- dice ---------- */

func d(sides int) int { return 1 + rand.IntN(max(1, sides)) }

var diceExpr = regexp.MustCompile(`([+-]?)(?:(\d+)d(\d+)|(\d+))`)

// roll adds up dice such as "2d6+3". A critical hit rolls every die twice.
func roll(expr string, crit bool) int { return rollWith(expr, crit, nil) }

// rollWith can change each die after it falls.
func rollWith(expr string, crit bool, fix func(v, sides int) int) int {
	total := 0
	for _, m := range diceExpr.FindAllStringSubmatch(strings.ReplaceAll(expr, " ", ""), -1) {
		n, _ := strconv.Atoi(m[4])
		if m[4] == "" {
			count, _ := strconv.Atoi(m[2])
			sides, _ := strconv.Atoi(m[3])
			count = min(40, count)
			if crit {
				count *= 2
			}
			for range count {
				v := d(sides)
				if fix != nil {
					v = fix(v, sides)
				}
				n += v
			}
		}
		if m[1] == "-" {
			n = -n
		}
		total += n
	}
	return max(0, total)
}

// d20 rolls with advantage when plus is set, disadvantage when minus is, and neither when both are.
func d20(bonus int, plus, minus, lucky bool) *Roll {
	one := func() int {
		r := d(20)
		if lucky && r == 1 {
			r = d(20)
		}
		return r
	}
	r := &Roll{Rolls: []int{one()}, Bonus: bonus}
	r.Pick = r.Rolls[0]
	if plus != minus {
		r.Rolls = append(r.Rolls, one())
		if plus {
			r.Adv, r.Pick = 1, slices.Max(r.Rolls)
		} else {
			r.Adv, r.Pick = -1, slices.Min(r.Rolls)
		}
	}
	r.Total = r.Pick + bonus
	return r
}

func (s *Seat) roll(bonus int, plus, minus bool) *Roll {
	if s.Armed {
		plus, s.Armed, s.Inspiration = true, false, false
	}
	return d20(bonus, plus, minus, rules.Species[s.Hero.Species].Lucky)
}

// roll is a d20 that players see. In their own action, a player who likes to roll by hand taps first.
func (g *Party) roll(s *Seat, w Waiting, plus, minus bool) *Roll {
	if s.Manual && g.roller == s && g.Wait != nil {
		w.ID = s.ID
		plus = plus || s.Armed
		if plus && !minus {
			w.Adv = 1
		} else if minus && !plus {
			w.Adv = -1
		}
		g.Roll = &w
		if !g.Wait() {
			g.roller = nil // they put the phone down, so the rest of this action rolls by itself
		}
		g.Roll = nil
	}
	r := s.roll(w.Bonus, plus, minus)
	r.Label, r.Why, r.DC = w.Label, w.Why, w.DC
	return r
}

func (s *Seat) blessing() int {
	if s.Effects.has("bless") {
		return d(4)
	}
	return 0
}

// lift adds a bardic die to a roll that would fail without it, and returns what it added.
func (s *Seat) lift(r *Roll, need int) int {
	if !s.Inspired || r.Total >= need {
		return 0
	}
	b := d(max(6, s.Muse))
	r.Total, r.Bonus, s.Inspired = r.Total+b, r.Bonus+b, false
	return b
}

func result(ok bool) string {
	if ok {
		return "success"
	}
	return "failure"
}

func (g *Party) check(s *Seat, skill string, dc int, why, mode string) (bool, error) {
	sh, ability, label, bonus := s.Sheet(), skill, "", 0
	if sk, ok := rules.Skills[skill]; ok {
		label, ability, bonus = sk[0], sk[1], sh.Skills[skill]
	} else if label = rules.Abilities[skill]; label != "" {
		bonus = sh.Mods[skill]
	} else {
		return false, bad("Unknown skill or ability: %s", skill)
	}
	if s.Hero.is("barbarian", 3) && s.Effects.has("rage") && slices.Contains([]string{"acrobatics", "intimidation", "perception", "stealth", "survival"}, skill) {
		bonus += max(0, sh.Mods["str"]-sh.Mods[ability])
		ability = "str"
	}
	r := g.roll(s, Waiting{Label: label, Why: why, Bonus: bonus, DC: clamp(dc, 5, 30)}, mode == "advantage" || s.Effects.has("foresight") || (s.Effects.has("rage", "enlarged") && ability == "str") || (skill == "athletics" && s.Hero.is("fighter", 3)), mode == "disadvantage" || s.Effects.has("poisoned") || (skill == "stealth" && sh.noisy))
	extra := ""
	if skill == "stealth" && s.Effects.has("trackless") {
		r.Total, r.Bonus = r.Total+10, r.Bonus+10
	}
	if b := s.lift(r, r.DC); b > 0 {
		extra = fmt.Sprintf(" with a bardic die (%d)", b)
	}
	if b := d(10); r.Total < r.DC && r.Total+b >= r.DC && s.Hero.is("fighter", 2) && s.Uses["secondwind"] > 0 {
		s.Uses["secondwind"]--
		r.Total, r.Bonus = r.Total+b, r.Bonus+b
		extra += fmt.Sprintf(" with a Second Wind (%d)", b)
	}
	if sk, ok := rules.Skills[skill]; ok && sk[0] != "" && r.Pick < 10 && s.Hero.is("rogue", 7) && slices.Contains(sh.Trained, skill) { // Reliable Talent
		r.Total += 10 - r.Pick
	}
	if ability == "cha" && r.Pick < 15 && s.Effects.has("glib") {
		r.Total += 15 - r.Pick
	}
	if ability == "str" {
		r.Total = max(r.Total, s.might())
	}
	extra += s.luck(r)
	r.OK = r.Total >= r.DC
	// Players see the numbers as a card. The text of a roll is only for the narrator, so it stays in English.
	g.log(Entry{T: "roll", Fresh: true, Who: s.Hero.Name, Roll: r, Text: fmt.Sprintf("%s rolls %s%s: %d against DC %d, %s.", s.Hero.Name, label, extra, r.Total, r.DC, result(r.OK))})
	return r.OK, nil
}

// might is the least that a strong enough barbarian gets on anything about Strength.
func (s *Seat) might() int {
	if s.Hero.is("barbarian", 18) {
		return s.Sheet().Scores["str"]
	}
	return 0
}

// luck is what helps a hero when a roll would fail: a fiend, fate, a bard's own art, or a rogue's luck.
func (s *Seat) luck(r *Roll) (how string) {
	muse := s.Hero.muse()
	for _, x := range []struct {
		id      string
		most, n int
		what    string
		when    bool
	}{
		{"luck", 10, d(10), "a fiend’s luck", !r.Attack},
		{"fate", 8, d(4) + d(4), "a twist of fate", true},
		{"inspire", muse, d(muse), "their own inspiration", s.Hero.is("bard", 14) && !strings.HasSuffix(r.Label, " save")},
		{"stroke", 20 - r.Pick, 20 - r.Pick, "a stroke of luck", true},
	} {
		if !x.when || s.Uses[x.id] == 0 || r.Total >= r.DC || r.Total+x.most < r.DC || r.Attack && r.Pick == 1 && x.id != "stroke" || x.id == "inspire" && r.Total+x.n < r.DC {
			continue
		}
		s.Uses[x.id]--
		r.Total, r.Bonus = r.Total+x.n, r.Bonus+x.n
		if x.id == "stroke" {
			r.Pick, r.Bonus = 20, r.Bonus-x.n
		}
		how += fmt.Sprintf(" with %s (%d)", x.what, x.n)
	}
	return how
}

// guardian is a paladin whose aura reaches a hero.
func (g *Party) guardian(s *Seat, level int) *Seat {
	for _, x := range g.standing() {
		if x.Hero.is("paladin", level) && !x.Effects.has(helpless...) && (x == s || g.touches(x, s, x.Hero.aura()) == nil) {
			return x
		}
	}
	return nil
}

// aura is how many squares the aura of a paladin reaches.
func (h *Hero) aura() int { return upTo(map[int]int{6: 2, 18: 6}, h.Level) }

func (g *Party) heroSave(s *Seat, ability string, dc int, why string, quiet bool) bool {
	mental := ability == "int" || ability == "wis" || ability == "cha"
	plus := s.Effects.has("foresight", "holyaura") || (quiet && s.Effects.has("extended")) || (rules.Species[s.Hero.Species].MentalSaves && mental) || (ability == "wis" && s.Effects.has("beacon")) || (ability == "dex" && (s.Effects.has("dodge", "hasted") || (s.Hero.Cls == "barbarian" && s.Hero.Level >= 2))) || (ability == "str" && s.Effects.has("rage", "enlarged")) || (quiet && s.Hero.has("mind")) // quiet saves keep up concentration
	minus, w := ability == "dex" && s.Effects.has("restrained"), Waiting{Label: rules.Abilities[ability] + " save", Why: why, Bonus: s.Sheet().Saves[ability] + s.blessing(), DC: dc}
	if x := g.guardian(s, 6); x != nil {
		w.Bonus += max(1, x.Sheet().Mods["cha"])
	}
	var r *Roll
	if quiet {
		r = s.roll(w.Bonus, plus, minus)
	} else {
		r = g.roll(s, w, plus, minus)
	}
	r.DC = dc
	if s.lift(r, dc); r.Total < dc && s.Uses["indomitable"] > 0 {
		s.Uses["indomitable"]--
		*r = *s.roll(w.Bonus+s.Hero.Level, plus, minus)
		r.Label, r.Why, r.DC = w.Label, w.Why, dc
		g.event("good", "%s refuses to give in and tries again (Indomitable).", "%s nggak mau nyerah dan nyoba lagi (Indomitable).", s.Hero.Name)
	}
	if r.Total < dc && s.Hero.is("monk", 14) && s.Uses["focus"] > 0 && !quiet {
		s.Uses["focus"]--
		*r = *s.roll(w.Bonus, plus, minus)
		r.Label, r.Why, r.DC = w.Label, w.Why, dc
		g.event("good", "%s spends 1 focus to try again (Disciplined Survivor).", "%s pakai 1 fokus buat nyoba lagi (Disciplined Survivor).", s.Hero.Name)
	}
	if ability == "str" {
		r.Total = max(r.Total, s.might())
	}
	s.luck(r)
	r.OK = r.Total >= dc && !((ability == "str" || ability == "dex") && s.Effects.has(helpless...))
	if !quiet {
		g.log(Entry{T: "roll", Fresh: true, Who: s.Hero.Name, Roll: r, Text: fmt.Sprintf("%s makes a %s: %d against DC %d, %s.", s.Hero.Name, r.Label, r.Total, dc, result(r.OK))})
	}
	return r.OK
}

func (f *Foe) save(ability string, dc int) bool { return f.resist(ability, dc, false) }

// resist is a save that may be at a disadvantage.
func (f *Foe) resist(ability string, dc int, minus bool) bool {
	if (ability == "str" || ability == "dex") && f.Effects.has(helpless...) {
		return false
	}
	minus = minus || f.Effects.has("staggered")
	f.Effects.drop("staggered")
	return d20(mod(f.monster().Abilities[slices.Index(AbilityKeys, ability)])-f.bane(), f.monster().Warded, minus || ability == "dex" && f.Effects.has("restrained"), false).Total >= dc
}

// defies reports whether a foe shrugs off magic that should stop it. The strongest ones can, a few times a fight.
func (g *Party) defies(f *Foe) bool {
	if f.Defies == 0 {
		return false
	}
	f.Defies--
	g.event("bad", "%s should give in, but shakes it off (Legendary Resistance).", "%s harusnya kena, tapi dia nggak mau kalah (Legendary Resistance).", f.Name)
	return true
}

// bane is what a cursed foe subtracts from its rolls.
func (f *Foe) bane() int {
	if f.Effects.has("baned") {
		return d(4)
	}
	return 0
}

/* ---------- hit points ---------- */

func (g *Party) hurtHero(s *Seat, amount int, kind, source string) int {
	if s.Dead || amount <= 0 {
		return 0
	}
	sh := s.Sheet()
	bond := s.Effects.find("bond")
	if kind == "psychic" && s.Effects.has("mindblank") {
		return 0
	}
	if s.Effects.has("superior") && kind != "force" || kind != "psychic" && kind != "radiant" && s.Hero.has("night") && g.gloomy() || slices.Contains(sh.Resist, kind) || bond != nil || (s.Effects.has("rage") && slices.Contains([]string{"bludgeoning", "piercing", "slashing"}, kind)) {
		amount /= 2
	}
	if s.Effects.has("resistance") {
		amount = max(0, amount-d(4))
	}
	if bond != nil {
		if x, err := g.Seat(bond.Src); err == nil && x.HP > 0 && amount > 0 {
			g.event("bad", "%s feels the same pain.", "%s ikut ngerasain sakitnya.", x.Hero.Name)
			g.hurtHero(x, amount, "", "")
		}
	}
	if sh.Giant == "stone" && s.Uses["giant"] > 0 && amount >= 5 && s.HP > 0 {
		s.Uses["giant"]--
		b := max(0, d(12)+sh.Mods["con"])
		amount = max(0, amount-b)
		g.event("", "%s’s skin turns to stone and shrugs off %d damage.", "Kulit %s jadi sekeras batu dan nahan %d damage.", s.Hero.Name, b)
	}
	if s.HP <= 0 {
		if s.stable() {
			s.Saves = [2]int{}
		}
		s.Saves[1]++
		if s.Saves[1] >= 3 {
			g.die(s)
		}
		return amount
	}
	soaked := min(s.Temp, amount)
	s.Temp -= soaked
	s.HP = max(0, s.HP-(amount-soaked))
	s.Effects.drop("asleep")
	if s.HP == 0 && s.Effects.has("deathward") {
		s.Effects.drop("deathward")
		s.HP = 1
		g.event("good", "%s should fall, but the Death Ward holds: 1 HP.", "%s harusnya tumbang, tapi Death Ward nahan: 1 HP.", s.Hero.Name)
	}
	if n := s.Uses["defiant"]; s.HP == 0 && s.Hero.is("barbarian", 11) && s.Effects.has("rage") && g.heroSave(s, "con", 10+5*n, "Relentless Rage", false) {
		s.Uses["defiant"]++
		s.HP = min(s.maxHP(), 2*s.Hero.Level)
		g.event("good", "%s is too angry to fall: %d HP (Relentless Rage).", "%s terlalu ngamuk buat tumbang: %d HP (Relentless Rage).", s.Hero.Name, s.HP)
	}
	if s.HP == 0 && s.Uses["relentless"] > 0 {
		s.Uses["relentless"] = 0
		s.HP = 1
		g.event("", "%s refuses to fall and stays up with 1 HP.", "%s nggak mau tumbang dan masih berdiri dengan 1 HP.", s.Hero.Name)
	}
	if s.HP == 0 {
		s.Saves = [2]int{}
		g.endConc(s)
		s.Effects.drop("rage", "dodge", "form", "grappled", "lured", "paralyzed")
		for _, x := range g.Seats {
			x.Effects = slices.DeleteFunc(x.Effects, func(e Effect) bool { return e.ID == "bond" && e.Src == s.ID })
		}
		if source != "" {
			g.event("bad", "%s falls unconscious to %s.", "%s pingsan gara-gara %s.", s.Hero.Name, source)
		} else {
			g.event("bad", "%s falls unconscious.", "%s pingsan.", s.Hero.Name)
		}
	} else if s.Conc != "" && !(s.Conc == "hunters-mark" && s.Hero.is("ranger", 13)) && !g.heroSave(s, "con", max(10, amount/2), "", true) {
		g.event("", "%s loses concentration on %s.", "Konsentrasi %s buyar, jadi %s berhenti.", s.Hero.Name, rules.Spells[s.Conc].Name)
		g.endConc(s)
	}
	return amount
}

// stable heroes are out cold, but no longer dying.
func (s *Seat) stable() bool { return s.HP <= 0 && s.Saves[0] >= 3 }

func (s *Seat) heal(amount int) int {
	if s.Dead {
		return 0
	}
	before := s.HP
	s.HP = max(before, min(s.maxHP(), before+max(0, amount)))
	s.Saves = [2]int{}
	return s.HP - before
}

func (g *Party) die(s *Seat) {
	s.Dead = true
	g.event("bad", "%s is out of this adventure. The hero survives in your roster.", "%s gugur dari petualangan ini. Tenang, pahlawannya masih ada di daftarmu.", s.Hero.Name)
}

func (g *Party) endConc(s *Seat) {
	if s.Conc == "" {
		return
	}
	s.Conc = ""
	mine := func(e Effect) bool { return e.Src == s.ID && e.Conc }
	for _, x := range g.Seats {
		hasted := x.Effects.has("hasted")
		if x.Effects = slices.DeleteFunc(x.Effects, mine); hasted && !x.Effects.has("hasted") && g.Combat != nil && x.HP > 0 {
			x.Effects.add(Effect{ID: "weary"})
			g.event("bad", "%s slows down and is too tired for a turn.", "%s melambat dan kecapekan satu giliran.", x.Hero.Name)
		}
	}
	if g.Combat != nil {
		delete(g.Combat.Spikes, s.ID)
		g.Combat.Fields = slices.DeleteFunc(g.Combat.Fields, func(z Field) bool { return z.By == s.ID && rules.Spells[z.Spell].Conc })
		for _, f := range g.Combat.Foes {
			gone := f.Effects.has("banished")
			if f.Effects = slices.DeleteFunc(f.Effects, mine); gone && !f.Effects.has("banished") {
				g.put(f.ID, g.Combat.Spots[f.ID]) // someone may stand there now
			}
		}
	}
}

func (g *Party) hurtFoe(f *Foe, amount int, kind string) int {
	m := f.monster()
	switch {
	case slices.Contains(m.Immune, kind):
		amount = 0
	case slices.Contains(m.Resist, kind):
		amount /= 2
	case slices.Contains(m.Weak, kind):
		amount *= 2
	}
	f.HP -= amount
	g.thaw()
	if k := m.Trick; k != nil && k.Conc && amount > 0 && slices.ContainsFunc(g.Seats, func(s *Seat) bool { return s.bound(f) }) && !f.save("con", max(10, amount/2)) {
		g.event("good", "%s loses concentration on %s.", "Konsentrasi %s buyar, jadi %s berhenti.", f.Name, k.Name)
		for _, s := range g.Seats {
			s.free(f, k.Does)
		}
	}
	if amount > 0 {
		if m.Regen > 0 && (kind == "fire" || kind == "acid") {
			f.Effects.add(Effect{ID: "scorched"})
		}
		f.Effects.drop("asleep", "turned", "dazzled", "cowed")
		if x := f.Effects.find("dominated"); x != nil && f.save("wis", x.DC) {
			f.Effects.drop("dominated")
		}
		if x := f.Effects.find("laughing"); x != nil && (f.save("wis", x.DC) || f.save("wis", x.DC)) {
			f.Effects.drop("laughing")
		}
	}
	if f.HP <= 0 && m.Fortitude && amount > 0 && kind != "radiant" && f.save("con", 5+amount) {
		f.HP = 1
		g.event("", "%s should be down, but keeps coming.", "%s harusnya udah tumbang, tapi masih maju terus.", f.Name)
	}
	if f.HP <= 0 {
		f.HP, f.Effects = 0, nil
		g.event("good", "%s is defeated.", "%s kalah.", f.Name)
		for _, s := range g.standing() { // a fiend rewards its warlock
			if t := g.Combat.Turn; s.Hero.is("warlock", 3) && (t != nil && t.ID == s.ID || apart(g.Combat.Spots[s.ID], g.Combat.Spots[f.ID]) <= 2) {
				s.Temp = max(s.Temp, s.Sheet().Mods["cha"]+s.Hero.Level, 1)
			}
		}
	}
	return amount
}

/* ---------- fights ---------- */

func (g *Party) startFight(groups []Group) error {
	if g.Combat != nil {
		return bad("A fight is already going on.")
	}
	// The rules expect a party. Alone, a hero faces weaker foes that attack once.
	percent := 100
	switch len(g.Seats) {
	case 1:
		percent = 60
	case 2:
		percent = 85
	}
	c := &Combat{At: -1, Round: 1}
	var names []string
	for _, group := range groups {
		m, ok := rules.Monsters[group.Monster]
		if !ok {
			return bad("Unknown monster %q. Use one of: %s", group.Monster, strings.Join(monsterKeys, ", "))
		}
		n, label := clamp(int(group.Count), 1, 8), cut(cmp.Or(group.Name, m.Name), 40)
		for i := 0; i < n && len(c.Foes) < 10; i++ {
			hp := (m.HP*percent + 99) / 100
			f := &Foe{ID: fmt.Sprintf("f%d-%d", g.Seq, len(c.Foes)), Type: group.Monster, Name: label, HP: hp, Max: hp, Breath: m.Breath != nil || m.Trick != nil, Defies: min(m.Defies, 2*len(g.Seats)-1), Far: m.Shot != nil && m.Shot.Range >= 16 && i%2 == 1}
			if n > 1 {
				f.Name = fmt.Sprintf("%s %d", label, i+1)
			}
			c.Foes, names = append(c.Foes, f), append(names, f.Name)
		}
	}
	if len(c.Foes) == 0 {
		return bad("A fight needs at least one foe.")
	}
	for _, s := range g.standing() {
		first := d(20)
		if s.Hero.is("fighter", 3) || s.Hero.is("barbarian", 7) || s.Effects.has("foresight") {
			first = max(first, d(20))
		}
		first += s.Sheet().Init
		c.Order = append(c.Order, Order{ID: s.ID, Hero: true, Init: first})
		if s.Hero.is("rogue", 17) { // Thief's Reflexes
			c.Order = append(c.Order, Order{s.ID, true, first - 10, true})
		}
		if h := s.Hero; s.Uses["metabolism"] > 0 && s.Uses["focus"] == 0 {
			s.Uses["metabolism"], s.Uses["focus"] = 0, h.Level
			g.event("good", "%s breathes deep: all focus is back, and %d HP.", "%s narik napas dalam: fokusnya penuh lagi, plus %d HP.", h.Name, s.heal(d(6)+h.Level))
		}
		s.brace()
	}
	for _, s := range g.Seats {
		s.Rested, s.Hero.Fresh = false, false
	}
	foeInit := map[string]int{}
	for _, f := range c.Foes {
		if _, ok := foeInit[f.Type]; !ok {
			foeInit[f.Type] = d(20) + mod(f.monster().Abilities[1])
		}
		c.Order = append(c.Order, Order{ID: f.ID, Init: foeInit[f.Type]})
	}
	// Heroes were added first, so a stable sort lets them win ties.
	slices.SortStableFunc(c.Order, func(a, b Order) int { return b.Init - a.Init })
	g.Combat = c
	g.lay()
	g.event("fight", "Roll for initiative! Against you: %s.", "Ayo bertarung! Lawan kalian: %s.", strings.Join(names, ", "))
	g.advance()
	return nil
}

// brace gives a hero back what their class recovers at the start of a fight.
func (s *Seat) brace() {
	h := s.Hero
	least := func(id string, n int) { s.Uses[id] = max(s.Uses[id], n) }
	if h.has("fate") {
		least("fate", 1)
	}
	switch {
	case h.is("bard", 18):
		least("inspire", 2)
	case h.is("druid", 20):
		least("wild", 1)
	case h.is("monk", 15):
		least("focus", 4)
	case h.is("barbarian", 15) && s.Uses["rage"] == 0 && s.Uses["persistent"] > 0:
		s.Uses["persistent"] = 0
		s.Uses["rage"] = freshUses(h, s.Sheet())["rage"]
	}
}

// advance plays foes and unconscious heroes until a hero can act or the fight ends.
func (g *Party) advance() {
	for range 400 {
		if g.over() {
			return
		}
		g.loosen()
		c := g.Combat
		c.At++
		if c.At >= len(c.Order) {
			c.At = 0
			c.Round++
			c.Order = slices.DeleteFunc(c.Order, func(o Order) bool { return o.Once })
		}
		o := c.Order[c.At]
		if !o.Hero {
			if i := slices.IndexFunc(c.Foes, func(f *Foe) bool { return f.ID == o.ID }); c.Foes[i].alive() {
				g.foeTurn(c.Foes[i])
			}
			continue
		}
		s, err := g.Seat(o.ID)
		if err != nil || s.Dead {
			continue
		}
		if s.HP <= 0 && s.Effects.has("lifeward") {
			g.event("good", "The aura of life wakes %s with %d HP.", "Aura kehidupan ngebangunin %s dengan %d HP.", s.Hero.Name, s.heal(1))
		}
		if s.Effects.has("regrowing") {
			s.heal(1)
		}
		g.bathe(s)
		if s.HP <= 0 {
			if !s.stable() {
				g.deathSave(s)
			}
			if s.HP <= 0 {
				continue
			}
		}
		s.Effects.drop("dodge", "reckless", "shield", "away")
		if s.Hero.is("fighter", 18) && s.HP <= s.maxHP()/2 {
			g.event("good", "%s fights on and regains %d HP (Survivor).", "%s nggak nyerah dan pulih %d HP (Survivor).", s.Hero.Name, s.heal(5+s.Sheet().Mods["con"]))
		}
		for _, x := range g.Seats {
			x.Effects = slices.DeleteFunc(x.Effects, func(e Effect) bool { return e.ID == "covered" && e.Src == s.ID })
		}
		c.Reacted = slices.DeleteFunc(c.Reacted, func(id string) bool { return id == s.ID })
		for _, f := range c.Foes {
			f.Effects = slices.DeleteFunc(f.Effects, func(e Effect) bool { return e.ID == "helped" && e.Src == s.ID })
		}
		if s.Effects.has("heroism") {
			s.Temp = max(s.Temp, s.Sheet().Mods["cha"], 1)
		}
		if s.Hero.is("fighter", 10) {
			s.Inspiration = true
		}
		c.Turn = &Turn{ID: s.ID, Action: 1, Bonus: 1, Steps: s.Sheet().Speed}
		if s.Effects.has("hasted") {
			c.Turn.Attacks = 1
		}
		g.rise(s)
		if x := s.Effects.find("lured"); x != nil {
			dc := x.DC
			if g.follow(s, x.Src); s.HP > 0 && g.heroSave(s, "wis", dc, g.tr("the song", "nyanyian itu"), false) {
				s.Effects.drop("lured")
				s.Effects.add(Effect{ID: "deaf"})
			}
			c.Turn = nil
			continue
		}
		if s.Effects.has("weary") || s.Effects.has(helpless...) {
			s.Effects.drop("weary")
			g.event("", "%s cannot act this turn.", "%s nggak bisa ngapa-ngapain giliran ini.", s.Hero.Name)
			for _, id := range helpless {
				if x := s.Effects.find(id); x != nil && (x.DC == 0 || g.heroSave(s, "wis", x.DC, "Hold Person", false)) {
					s.Effects.drop(id)
				}
			}
			c.Turn = nil
			continue
		}
		return
	}
}

func (g *Party) endTurn() {
	if g.Combat != nil {
		if t, s := g.Combat.Turn, g.Acting(); s != nil && s.ID == t.ID && t.Frozen > 0 {
			g.freeze(s, t.Frozen-1)
			return
		}
		if s := g.Acting(); s != nil {
			for i := range s.Effects {
				s.Effects[i].N -= b2i(s.Effects[i].ID == "unseen" && s.Effects[i].Once)
			}
			s.Effects = slices.DeleteFunc(s.Effects, func(e Effect) bool { return e.ID == "unseen" && e.Once && e.N <= 0 })
		}
		if s := g.Acting(); s != nil && s.Effects.has("blink") && d(6) >= 4 {
			s.Effects.add(Effect{ID: "away"})
			g.event("good", "%s flickers out of this world until the next turn.", "%s ngilang dari dunia ini sampai giliran berikutnya.", s.Hero.Name)
		}
		if s := g.Acting(); s != nil {
			if s.Hero.is("monk", 10) {
				s.Effects.drop("poisoned", "scared")
			}
			if x := s.Effects.find("scared"); x != nil && g.heroSave(s, "wis", x.DC, g.tr("the fear", "rasa takut"), false) {
				s.Effects.drop("scared")
			}
		}
		g.Combat.Turn = nil
		g.advance()
	}
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}

// freeze starts a turn of a hero while time stands still, with some more to come.
func (g *Party) freeze(s *Seat, more int) {
	g.Combat.Turn = &Turn{ID: s.ID, Action: 1, Bonus: 1, Steps: s.Sheet().Speed, Free: true, Frozen: more}
	g.event("good", "Time stands still for everyone but %s. Turns left after this one: %d.", "Waktu berhenti buat semua orang kecuali %s. Sisa giliran setelah ini: %d.", s.Hero.Name, more)
}

// thaw lets time go on, once a hero touches a foe.
func (g *Party) thaw() {
	if t := g.Combat.Turn; t != nil && t.Frozen > 0 {
		t.Frozen = 0
		g.event("", "Time goes on.", "Waktu jalan lagi.")
	}
}

// bathe heals a hero who stands in a pillar of heavenly light.
func (g *Party) bathe(s *Seat) {
	for _, z := range g.Combat.Fields {
		sp := rules.Spells[z.Spell]
		if x, err := g.Seat(z.By); err == nil && z.Spell == "conjure-celestial" && slices.Contains(z.Cells, g.Combat.Spots[s.ID]) && s.HP < s.maxHP() {
			g.event("good", "The light heals %s: %d HP.", "Cahaya itu mulihin %s: %d HP.", s.Hero.Name, s.heal(roll(sp.more("4d12", z.Up), false)+x.Sheet().SpellMod))
		}
	}
}

// gloomy reports whether a fight is in a dark place.
func (g *Party) gloomy() bool {
	return g.Combat != nil && slices.Contains([]string{"dungeon", "cellar", "crypt", "cave", "tunnel", "lair", "graveyard", "stairs"}, g.Combat.Scene)
}

func (g *Party) deathSave(s *Seat) {
	r := d(20)
	if s.Effects.has("beacon", "foresight") || s.Hero.is("fighter", 18) {
		r = max(r, d(20))
	}
	if r == 20 || r >= 18 && s.Hero.is("fighter", 18) {
		s.HP, s.Saves = 1, [2]int{}
		g.event("good", "%s rolls a natural 20 and gets back up with 1 HP!", "%s dapet angka 20 dan bangun lagi dengan 1 HP!", s.Hero.Name)
		return
	}
	switch {
	case r >= 10:
		s.Saves[0]++
	case r == 1:
		s.Saves[1] += 2
	default:
		s.Saves[1]++
	}
	g.event("", "%s makes a death save: %d (%d good, %d bad).", "%s lagi antara hidup dan mati: %d (%d berhasil, %d gagal).", s.Hero.Name, r, min(3, s.Saves[0]), min(3, s.Saves[1]))
	if s.Saves[1] >= 3 {
		g.die(s)
	} else if s.Saves[0] >= 3 {
		g.event("good", "%s is stable: out cold, but no longer dying.", "%s udah stabil: masih pingsan, tapi nggak sekarat lagi.", s.Hero.Name)
	}
}

// over ends the fight when one side is down.
func (g *Party) over() bool {
	c := g.Combat
	if len(c.living()) == 0 {
		xp := 0
		for _, f := range c.Foes {
			if !f.Fled {
				xp += f.monster().XP
			}
		}
		xp /= len(g.Seats)
		g.Cleared = union(g.Cleared, []string{g.here().ID})
		g.endFight()
		g.event("good", "The fight is won. Everyone gains %d XP.", "Kalian menang! Semua dapet %d XP.", xp)
		g.giveXP(xp)
		for _, s := range g.Seats {
			if s.HP <= 0 && !s.Dead {
				s.HP, s.Saves = 1, [2]int{}
			}
		}
		return true
	}
	if len(g.standing()) == 0 {
		g.endFight()
		g.setback()
		return true
	}
	return false
}

// setback: everyone is down. Friendly table rule: the party wakes up somewhere safe, poorer.
func (g *Party) setback() {
	lost := 0
	for _, s := range g.Seats {
		lost += s.Hero.Gold / 2
		s.Hero.Gold -= s.Hero.Gold / 2
		s.restore()
	}
	g.Place, g.Camp = g.Adventure.Places[0].ID, nil
	g.sleep()
	g.event("bad", "The whole party is down. They wake the next day, patched up, at %s, %d gold poorer. The danger is still out there.", "Semuanya tumbang. Besoknya kalian sadar dan udah dirawat di %s, tapi %d emas hilang. Bahayanya masih ada di luar sana.", g.here().Name, lost)
	g.meet()
}

func (g *Party) endFight() {
	g.Combat = nil
	for _, s := range g.Seats {
		s.Effects.drop("rage", "dodge", "reckless", "bless", "faith", "heroism", "hidden", "sorcery", "blur", "evilward", "dragonbreath", "sacred", "steady", "meta",
			"beacon", "blink", "away", "hasted", "weary", "guardians", "elementals", "fireshield", "antilife", "unseen", "holyaura", "globe", "extended", "grove", "covered", "superior", "nimbus", "trick", "grappled", "restrained", "prone", "poisoned", "stunned", "paralyzed", "asleep", "lured", "deaf", "scared", "braced",
			"shield", "resistance", "shillelagh", "divinefavor", "swiftfeet", "sanctuary", "enlarged", "flameblade", "mirror", "jumping", "invisible", "trackless")
		s.Conc, s.Temp = "", 0
	}
}

// catchUp hands out the uses of powers that a hero has not had before.
func (s *Seat) catchUp() {
	sh := s.Sheet()
	for k, n := range sh.Free {
		if _, ok := s.Free[k]; !ok && s.Free != nil {
			s.Free[k] = n
		}
	}
	for k, n := range freshUses(s.Hero, sh) {
		if _, ok := s.Uses[k]; !ok && s.Uses != nil {
			s.Uses[k] = n
		}
	}
}

func (g *Party) giveXP(xp int) {
	for _, s := range g.Seats {
		before, level := s.Sheet().HPMax, s.Hero.Level
		for _, up := range s.Hero.gainXP(xp) {
			g.event("good", "%s reaches level %d! Gained: %s.", "%s naik ke level %d! Dapet: %s.", s.Hero.Name, up.level, cmp.Or(strings.Join(up.got, ", "), "HP"))
			sh := s.Sheet()
			s.HP += sh.HPMax - before
			before = sh.HPMax
			s.Slots, s.Uses = slices.Clone(sh.Slots), freshUses(s.Hero, sh)
			s.catchUp()
		}
		if s.Hero.Level > level && slices.ContainsFunc(s.Hero.Decisions(false), func(d Decision) bool { return d.New }) {
			g.event("good", "%s has new choices to make, on the Skills page.", "%s bisa milih kemampuan baru di halaman Keahlian.", s.Hero.Name)
		}
	}
}

/* ---------- hero turns ---------- */

// Action is a button press or a sentence from a player.
type Action struct {
	Type   string   `json:"type"`
	Target string   `json:"target"`
	Weapon string   `json:"weapon"`
	Smite  bool     `json:"smite"`
	Spell  string   `json:"spell"`
	ID     string   `json:"id"` // ability
	At     *int     `json:"at"` // a square to walk to, or how to aim an area
	Text   string   `json:"text"`
	Place  string   `json:"place"`
	Alone  bool     `json:"alone"` // moves without the rest of the party
	Kind   string   `json:"kind"`  // of rest
	Manual bool     `json:"manual"`
	again  bool     // a spell that is still going
	Picks  []string `json:"picks"`  // for a choice
	Skill  string   `json:"skill"`  // to do what Text says
	Item   string   `json:"item"`   // from the pack, by name
	Amount int      `json:"amount"` // of gold
}

// ally finds a friend to help, or the hero themselves.
func (g *Party) ally(id string, self *Seat) *Seat {
	if s, err := g.Seat(id); err == nil && !s.Dead {
		return s
	}
	return self
}

func (g *Party) strike(s *Seat, f *Foe, a Attack) bool {
	f = g.swap(f)
	sh, t, m := s.Sheet(), cmp.Or(g.Combat.Turn, &Turn{}), f.monster() // a free attack comes outside the hero’s own turn
	from, to := g.Combat.Spots[s.ID], g.Combat.Spots[f.ID]
	aim, _ := g.aim(s, f, a)
	g.thaw()
	var plan []string // what a class does with this blow
	if !a.spell {
		plan = s.tricks()
	}
	brutal := slices.ContainsFunc(plan, func(id string) bool {
		return slices.Contains([]string{"forceful", "hamstring", "stagger", "sunder"}, id)
	}) && s.Effects.has("reckless") && a.Ability == "str" && aim.Adv >= 0 && t.once("brutal")
	if brutal {
		aim.Adv = 0
	}
	if m := map[string]string{"m-push": "push", "m-sap": "sap", "m-slow": "slow"}[strings.Join(plan, "")]; m != "" && a.Mastery != "" {
		a.Mastery = m
	}
	if slices.Contains(m.Resist, a.Type) && slices.Contains([]string{"bludgeoning", "piercing", "slashing"}, a.Type) && s.Hero.has("offense") {
		a.Type = "force"
	}
	if a.ID == "unarmed" && s.Hero.is("monk", 6) && !slices.Contains(m.Weak, a.Type) {
		a.Type = "force"
	}
	hid := s.Effects.has("hidden")
	frozen := f.Effects.has(helpless...)
	r := g.roll(s, Waiting{Label: a.Name, Why: g.tr("against %s", "melawan %s", f.Name), Bonus: a.Hit + s.blessing()},
		aim.Adv > 0, aim.Adv < 0)
	f.Effects.drop("exposed")
	f.Effects = slices.DeleteFunc(f.Effects, func(e Effect) bool { return e.ID == "vexed" && e.Src == s.ID })
	if f.helped(s) {
		f.Effects.drop("helped")
	}
	f.Effects = slices.DeleteFunc(f.Effects, func(e Effect) bool { return e.ID == "sundered" && e.Src != s.ID })
	s.Effects.drop("hidden", "steady", "invisible", "sanctuary")
	r.Attack, r.DC = true, f.ac()+aim.Cover
	if a.seek && (r.Pick == 1 || r.Total < r.DC) && t.once("seek") {
		x := s.roll(r.Bonus, aim.Adv > 0, aim.Adv < 0)
		r.Rolls, r.Pick, r.Total = x.Rolls, x.Pick, x.Total
	}
	if r.Pick != 1 {
		s.lift(r, r.DC)
	}
	s.luck(r)
	if m.Parry > 0 && !a.spell && apart(from, to) <= max(1, a.reach) && r.Pick != 20 && r.Total >= r.DC && r.Total < r.DC+m.Parry && f.ready(g.Combat) {
		r.DC += m.Parry
		g.Combat.Reacted = append(g.Combat.Reacted, f.ID)
		g.event("", "%s parries the blow.", "%s nangkis serangan itu.", f.Name)
	}
	r.OK = r.Pick == 20 || (r.Pick != 1 && r.Total >= r.DC)
	if !r.OK && t.ID == s.ID && s.Hero.has("prowess") && t.once("prowess") {
		r.OK = true
		g.event("good", "%s should miss, but hits anyway (Combat Prowess).", "%s harusnya meleset, tapi tetap kena (Combat Prowess).", s.Hero.Name)
	}
	r.Crit = r.OK && (r.Pick == 20 || !a.spell && s.Hero.Cls == "fighter" && r.Pick >= upTo(map[int]int{1: 20, 3: 19, 15: 18}, s.Hero.Level) || (frozen && apart(from, to) <= 1))
	// The card goes in before "is defeated"; its text follows once the damage is known.
	card := g.log(Entry{T: "roll", Fresh: true, Who: s.Hero.Name, Roll: r})
	if !r.OK {
		card.Text = fmt.Sprintf("%s attacks %s with %s: %d, a miss.", s.Hero.Name, f.Name, a.Name, r.Total)
		if s.Hero.is("fighter", 13) && !a.spell { // Studied Attacks
			f.Effects.add(Effect{ID: "vexed", Src: s.ID})
		}
		if a.Mastery == "graze" && a.Bonus > 0 {
			n := g.hurtFoe(f, a.Bonus, a.Type)
			g.event("", "The blow still grazes %s for %d damage.", "Serangannya masih nyerempet %s, %d damage.", f.Name, n)
		} else if a.potent {
			n := g.hurtFoe(f, rollWith(a.Dmg, false, a.fix)/2, a.Type)
			g.event("", "The spell still hurts %s for %d damage.", "Mantranya masih ngelukain %s, %d damage.", f.Name, n)
		}
		return false
	}

	dmg := rollWith(a.Dmg, r.Crit, a.fix)
	var notes []string
	var sly []string // what a rogue gives up dice of Sneak Attack for
	extra := func(dice, what string) {
		n := roll(dice, r.Crit)
		dmg += n
		notes = append(notes, fmt.Sprintf("%d %s", n, what))
	}
	if !a.spell && sh.Savage && !t.Savage {
		t.Savage = true
		dmg = max(dmg, rollWith(a.Dmg, r.Crit, a.fix))
	}
	dmg += a.Bonus
	if r.Pick == 20 && s.Hero.has("offense") {
		for _, k := range s.Hero.picks("boost") {
			dmg += sh.Scores[k]
			notes = append(notes, fmt.Sprintf("%d from an overwhelming strike", sh.Scores[k]))
		}
	}
	if !a.spell && !a.Ranged && s.Hero.is("paladin", 11) {
		extra("1d8", "radiant")
	}
	if s.Effects.has("rage") && a.Ability == "str" {
		dmg += s.Hero.anger()
		if s.Hero.is("barbarian", 3) && s.Effects.has("reckless") && t.ID == s.ID && t.once("frenzy") {
			extra(fmt.Sprintf("%dd6", s.Hero.anger()), "frenzy")
		}
	}
	if !a.spell && f.HP < f.Max && s.Hero.has("colossus") && t.once("colossus") {
		extra("1d8", "to a wounded foe")
	}
	if brutal {
		extra(s.Hero.brutality(), "brutal")
	}
	if !a.spell && (s.Hero.has("divine") || s.Hero.has("primal")) && t.once("divine") {
		extra(s.Hero.divine(), "from their power")
	}
	if a.ID == "blade" && s.Hero.has("lifedrinker") && t.once("lifedrinker") {
		extra("1d6", "drained")
		s.heal(max(1, roll("1d8", false)+sh.Mods["con"]))
	}
	if !a.spell && s.Hero.Cls == "rogue" && !t.Sneak && (a.Finesse || a.Ranged) && (r.Adv > 0 || (r.Adv == 0 && g.beside(to, s))) {
		t.Sneak = true
		n := (s.Hero.Level + 1) / 2
		for _, id := range plan {
			if cost := sneaky[id]; cost > 0 && cost <= n {
				sly = append(sly, id)
				n -= cost
			}
		}
		s.Effects.drop("trick")
		extra(fmt.Sprintf("%dd6", n), "sneak attack")
	}
	if !a.spell && s.Effects.has("divinefavor") {
		extra("1d4", "radiant")
	}
	if !a.spell && s.Effects.has("enlarged") {
		extra("1d4", "from their size")
	}
	with := rules.Spells[a.with]
	if with.Dmg != "" {
		extra(with.more(with.Dmg, a.up), with.Type)
	}
	if a.smite > 0 {
		n := a.smite + 1
		if m.Kind == "undead" {
			n++
		}
		extra(fmt.Sprintf("%dd8", n), "radiant smite")
	}
	if s.Uses["giant"] > 0 && !a.spell && !t.Giant && sh.Giant != "stone" {
		t.Giant = true
		s.Uses["giant"]--
		switch sh.Giant {
		case "hill":
			f.Effects.add(Effect{ID: "prone"})
			notes = append(notes, "knocked prone")
		case "fire":
			extra("1d10", "fire")
		case "frost":
			extra("1d6", "cold")
		}
	}
	if slices.ContainsFunc(f.Effects, func(e Effect) bool { return e.ID == "marked" && e.Src == s.ID }) {
		extra(s.Hero.prey(), "from the mark")
		if s.Hero.is("ranger", 11) && t.once("prey") {
			defer func() {
				for _, x := range g.Combat.living() {
					if _, seen := g.sight(to, g.Combat.Spots[x.ID]); x != f && seen && apart(to, g.Combat.Spots[x.ID]) <= 6 {
						g.event("", "The mark also hurts %s for %d damage.", "Tandanya ikut ngelukain %s, %d damage.", x.Name, g.hurtFoe(x, roll(s.Hero.prey(), false), "force"))
						return
					}
				}
			}()
		}
	}
	if slices.ContainsFunc(f.Effects, func(e Effect) bool { return e.ID == "cursed" && e.Src == s.ID }) {
		extra("1d8", "from the curse")
	}
	if s.Effects.has("elementals") && apart(from, to) <= 3 {
		extra("2d8", "from the elementals")
	}
	r.Dmg = g.hurtFoe(f, dmg, a.Type)

	verb, after := "hits", ""
	if r.Crit {
		verb = "lands a critical hit on"
	}
	if r.Dmg < dmg {
		after = " after its resistance"
	} else if r.Dmg > dmg {
		after = " after its weakness"
	}
	if notes != nil {
		after += " (" + strings.Join(notes, ", ") + ")"
	}
	card.Text = fmt.Sprintf("%s %s %s with %s for %d damage%s.", s.Hero.Name, verb, f.Name, a.Name, r.Dmg, after)

	if f.alive() && s.Effects.form() != nil && s.Effects.form().Attack.Does == "prone" {
		f.Effects.add(Effect{ID: "prone"})
		g.event("", "%s is knocked prone.", "%s jatuh telentang.", f.Name)
	}
	if f.alive() {
		switch a.Mastery {
		case "vex":
			f.Effects.add(Effect{ID: "vexed", Src: s.ID})
		case "sap":
			f.Effects.add(Effect{ID: "sapped"})
		case "slow":
			f.Effects.add(Effect{ID: "slowed"})
		case "push":
			g.push(f, from, 2)
		case "topple":
			if !f.save("con", 8+sh.Prof+a.Bonus) {
				f.Effects.add(Effect{ID: "prone"})
				g.event("", "%s is knocked prone.", "%s jatuh telentang.", f.Name)
			}
		}
		switch dc := 8 + sh.Prof + sh.Mods["wis"]; a.rider {
		case "":
		case "trip":
			if !f.save("dex", dc) {
				f.Effects.add(Effect{ID: "prone"})
				g.event("", "%s is knocked prone.", "%s jatuh telentang.", f.Name)
			}
		case "shove":
			if !f.save("str", dc) {
				g.push(f, from, 3)
			}
		default:
			f.Effects.add(Effect{ID: a.rider})
		}
	}
	if slices.Contains(plan, "stun") && f.alive() && s.Uses["focus"] > 0 && apart(from, to) <= 1 {
		s.Effects.drop("trick")
		s.Uses["focus"]--
		if f.save("con", 8+sh.Prof+sh.Mods["wis"]) || g.defies(f) {
			f.Effects.add(Effect{ID: "slowed"})
			f.Effects.add(Effect{ID: "exposed"})
			g.event("", "%s staggers, but stays up (Stunning Strike).", "%s sempoyongan, tapi masih sadar (Stunning Strike).", f.Name)
		} else {
			g.condition(f, Effect{ID: "stunned", Src: s.ID, Once: true})
		}
	}
	if slices.Contains(plan, "palm") && a.ID == "unarmed" && f.alive() && s.Uses["focus"] >= 4 {
		s.Effects.drop("trick")
		s.Uses["focus"] -= 4
		for _, x := range g.Combat.Foes {
			x.Effects = slices.DeleteFunc(x.Effects, func(e Effect) bool { return e.ID == "quivering" && e.Src == s.ID })
		}
		f.Effects.add(Effect{ID: "quivering", Src: s.ID})
		g.event("", "Deadly vibrations start in the body of %s.", "Getaran mematikan mulai di badan %s.", f.Name)
	}
	if slices.Contains(s.tricks(), "hell") && f.alive() && s.Uses["hell"] > 0 {
		s.Effects.drop("trick")
		s.Uses["hell"]--
		if f.save("cha", sh.SpellDC) || g.defies(f) {
			g.event("", "%s resists.", "%s berhasil nahan.", f.Name)
		} else {
			n := 0
			if m.Kind != "fiend" {
				n = g.hurtFoe(f, roll("8d10", false), "psychic")
			}
			g.event("", "%s falls through hell and back: %d damage.", "%s jatuh nembus neraka terus balik lagi: %d damage.", f.Name, n)
			if f.alive() {
				g.condition(f, Effect{ID: "stunned", Src: s.ID, Once: true})
			}
		}
	}
	ploy := func(save string, e Effect) {
		if e.DC = 8 + sh.Prof + sh.Mods["dex"]; f.alive() && !f.save(save, e.DC) && !(e.ID != "prone" && g.defies(f)) {
			g.condition(f, e)
		}
	}
	for _, id := range sly {
		switch id {
		case "trip":
			ploy("dex", Effect{ID: "prone"})
		case "stealth":
			if hid && g.unseen(s) {
				s.Effects.add(Effect{ID: "hidden"})
			}
		case "withdraw":
			t.Steps, t.Free = t.Steps+sh.Speed/2, true
		case "daze":
			ploy("con", Effect{ID: "dazed"})
		case "obscure":
			ploy("dex", Effect{ID: "blinded", Once: true})
		case "knockout":
			ploy("con", Effect{ID: "asleep", Save: "con"})
		}
	}
	if brutal && f.alive() {
		for _, id := range plan {
			switch id {
			case "forceful":
				g.push(f, from, 3)
			case "hamstring":
				f.Effects.add(Effect{ID: "slowed"})
				g.event("", "%s limps.", "%s jadi pincang.", f.Name)
			case "stagger":
				f.Effects.add(Effect{ID: "staggered"})
				f.Effects.add(Effect{ID: "addled"})
				g.event("", "%s staggers.", "%s sempoyongan.", f.Name)
			case "sunder":
				f.Effects.add(Effect{ID: "sundered", Src: s.ID})
				g.event("", "The guard of %s is broken, so friends hit it more easily.", "Pertahanan %s jebol, jadi temanmu lebih gampang ngenain.", f.Name)
			}
		}
	}
	if a.smite > 0 && s.Hero.is("paladin", 15) {
		for _, x := range g.standing() {
			if g.touches(s, x, s.Hero.aura()) == nil {
				x.Effects.add(Effect{ID: "covered", Src: s.ID})
			}
		}
	}
	if a.with != "" && f.alive() {
		if with.Conc {
			g.endConc(s)
			s.Conc, s.Up = a.with, a.up
		}
		dc := sh.SpellDC
		if a.with == "ensnaring-strike" && f.save(with.Save, dc) {
			g.event("", "%s resists.", "%s berhasil nahan.", f.Name)
		} else {
			g.condition(f, Effect{ID: with.Effect, Src: s.ID, Conc: with.Conc, DC: dc, Spell: a.with, N: a.up})
		}
	}
	if a.drain {
		s.heal(r.Dmg / 2)
	}
	if r.Crit && t.ID == s.ID && s.Hero.is("fighter", 3) {
		t.Steps, t.Free = t.Steps+sh.Speed/2, true
	}
	if a.Mastery == "cleave" {
		if x := g.beyond(s, f, to, a); x != nil && t.once("cleave") {
			b := a
			b.Bonus, b.smite, b.with = min(0, a.Bonus), 0, ""
			g.strike(s, x, b)
		}
	}
	return true
}

// sneaky is the dice of Sneak Attack that each trick of a rogue costs.
var sneaky = map[string]int{"trip": 1, "withdraw": 1, "stealth": 1, "daze": 2, "obscure": 3, "knockout": 6}

// tricks are what a hero wants to do with the next blow or spell.
func (s *Seat) tricks() (ids []string) {
	for _, e := range s.Effects {
		if e.ID == "trick" {
			ids = append(ids, e.Src)
		}
	}
	return ids
}

// ready reports whether a foe can still do something quick this round.
func (f *Foe) ready(c *Combat) bool {
	return !slices.Contains(c.Reacted, f.ID) && !f.Effects.has(idle...) && !f.Effects.has("sluggish")
}

// swap lets a boss pull a friend into its place, who is then the target.
func (g *Party) swap(f *Foe) *Foe {
	c := g.Combat
	if !f.monster().Swaps || !f.ready(c) {
		return f
	}
	for _, x := range c.living() {
		if x != f && !x.monster().Swaps && apart(c.Spots[x.ID], c.Spots[f.ID]) <= 1 {
			c.Reacted = append(c.Reacted, f.ID)
			c.Spots[x.ID], c.Spots[f.ID] = c.Spots[f.ID], c.Spots[x.ID]
			g.event("", "%s pulls %s in front of itself!", "%s narik %s buat jadi tameng!", f.Name, x.Name)
			return x
		}
	}
	return f
}

// beyond finds a second foe that an attack can reach, next to the first.
func (g *Party) beyond(s *Seat, f *Foe, spot int, a Attack) *Foe {
	for _, x := range g.Combat.living() {
		if _, err := g.aim(s, x, a); err == nil && x != f && apart(g.Combat.Spots[x.ID], spot) <= 1 {
			return x
		}
	}
	return nil
}

// strikeAgain hits the target, or another foe in reach once it is down.
func (g *Party) strikeAgain(s *Seat, f *Foe, a Attack) {
	if !f.alive() {
		if f, _ = g.target(s, "", a); f == nil {
			return
		}
	}
	g.strike(s, f, a)
}

// circled reports whether a druid gets this spell of their land without a slot.
func (s *Seat) circled(id string) bool {
	return s.Uses["circle"] > 0 && slices.ContainsFunc(s.Hero.picks("land"), func(land string) bool {
		return slices.Contains(spellsBy(rules.Options[land].Always, s.Hero.Level), id)
	})
}

func (s *Seat) canCast(id string) bool {
	level := rules.Spells[id].Level
	return level == 0 || s.circled(id) || s.Free[id] > 0 || s.Hero.atWill(id) || s.slotFor(level) > 0
}

// slotFor finds the lowest free slot of at least this level, or 0.
func (s *Seat) slotFor(level int) int {
	for l := level; l <= len(s.Slots); l++ {
		if s.Slots[l-1] > 0 {
			return l
		}
	}
	return 0
}

func (s *Seat) paySlot(id string) (int, error) {
	sp := rules.Spells[id]
	if sp.Level == 0 || s.Hero.atWill(id) {
		return sp.Level, nil
	}
	if s.Free[id] > 0 {
		s.Free[id]--
		return sp.Level, nil
	}
	if s.circled(id) {
		s.Uses["circle"]--
		return sp.Level, nil
	}
	l := s.slotFor(sp.Level)
	if l == 0 {
		return 0, bad("No spell slots left for %s.", sp.Name)
	}
	if !(l <= 4 && s.Hero.has("recall") && d(4) == l) {
		s.Slots[l-1]--
	}
	return l, nil
}

// spendSpell is for spells whose effect the narrator decides.
func (g *Party) spendSpell(s *Seat, id string) error {
	if !s.Sheet().knows(id) {
		return bad("Your hero does not know that spell.")
	}
	if rules.Spells[id].Ritual && g.Combat == nil {
		g.At += 10
	} else if _, err := s.paySlot(id); err != nil {
		return err
	}
	g.event("", "%s casts %s.", "%s pakai %s.", s.Hero.Name, rules.Spells[id].Name)
	return nil
}

var conditionsID = map[string]string{"stunned": "bengong", "restrained": "terjerat", "outlined": "jadi bercahaya", "asleep": "ketiduran", "paralyzed": "nggak bisa gerak", "prone": "jatuh", "exposed": "lagi lengah", "turned": "ketakutan",
	"baned": "kena kutukan", "blinded": "nggak bisa ngeliat", "laughing": "ketawa nggak berhenti", "haunted": "diteror bayangan", "weakened": "jadi lemah", "burning": "kebakar", "cursed": "kena kutukan", "afraid": "ketakutan", "dazzled": "bengong ngeliat cahaya", "sluggish": "jadi lambat banget", "banished": "ngilang dari dunia ini", "confused": "linglung", "dominated": "nurut sama musuhnya", "cowed": "gemetar ketakutan",
	"dazed": "pusing", "scared": "ketakutan", "dancing": "joget nggak bisa berhenti", "petrified": "jadi batu", "befuddled": "kacau pikirannya"}

// cast reports whether the narrator should work out the effect.
func (g *Party) cast(s *Seat, act Action) (story bool, err error) {
	sh, id, sp, name := s.Sheet(), act.Spell, rules.Spells[act.Spell], s.Hero.Name
	switch {
	case sp.Kind == "smite":
		return false, bad("That spell is part of an attack.")
	case sp.Kind == "reaction":
		return false, bad("That spell happens by itself when a foe hits you.")
	case sp.Slow && g.Combat != nil:
		return false, bad("That takes ten minutes. Do it after the fight.")
	}
	if sp.Kind == "story" || (g.Combat == nil && sp.Kind != "heal" && sp.Kind != "ward") {
		if !g.isTurn(s) {
			return false, bad("Wait for your turn.")
		}
		return true, g.spendSpell(s, id)
	}
	if !act.again && s.Effects.has("form") && !s.Hero.is("druid", 18) {
		return false, bad("Animals cannot cast spells. Return to your own shape first.")
	}
	if !act.again && !sh.knows(id) {
		return false, bad("Your hero does not know that spell.")
	}
	if s.Effects.has("rage") {
		return false, bad("You are too angry to cast spells.")
	}
	var t *Turn
	meta, quick := s.metas(), false
	if g.Combat != nil {
		t = g.Combat.Turn
		if act.again {
			sp.Bonus, meta = sp.Again == "bonus", nil
		}
		if quick = slices.Contains(meta, "quickened") && !sp.Bonus && !t.Cast; quick {
			sp.Bonus = true
		}
		if !sp.Bonus && t.Surged {
			return false, bad("Your extra action is not for magic.")
		}
		if sp.Bonus && t.Bonus == 0 {
			return false, bad("You have used your bonus action.")
		}
		free := act.again && sp.Again == "free"
		if !sp.Bonus && t.Action == 0 && !free {
			return false, bad("You have used your action.")
		}
		if !act.again && sp.Level > 0 && t.Cast && s.Free[id] == 0 && !s.circled(id) && !s.Hero.atWill(id) {
			return false, bad("Only one spell slot per turn.")
		}
	}
	var target *Foe
	var area Area
	friend := g.ally(act.Target, s)
	switch {
	case sp.Area != "":
		area, err = g.area(s, sp.Area, sp.Size/5, act.At)
	case sp.Kind == "heat" && act.again:
		target, err = g.target(s, g.heated(s), sh.spell(id))
	case sp.hostile() && act.again:
		target, err = g.nearest(s, act.Target, sh.spell(id))
	case sp.hostile():
		target, err = g.target(s, act.Target, sh.spell(id))
	case sp.Effect == "revive":
		i := slices.IndexFunc(g.Seats, func(x *Seat) bool { return x.Dead && g.touches(s, x, 1) == nil })
		if i < 0 {
			err = bad("Nobody next to you has died.")
			break
		}
		friend = g.Seats[i]
	case sp.Effect == "stable" && (friend.HP > 0 || friend.stable()):
		err = bad("That friend is not dying.")
	case sp.Effect == "bond" && friend == s:
		err = bad("Choose a friend for this.")
	case sp.Effect == "shillelagh" && sh.staff() == nil:
		err = bad("You need a quarterstaff for this.")
	case sp.Slow && sp.Effect == "" && !slices.ContainsFunc(g.Seats, func(x *Seat) bool { return !x.Dead && !x.Effects.has("prayed") }):
		err = bad("Everyone has already prayed today. Sleep first.")
	case !sp.Party && !sp.Self:
		err = g.touches(s, friend, sp.Range/5)
	}
	if err != nil {
		return false, err
	}
	slot, level := sp.Level > 0 && s.Free[id] == 0 && !s.circled(id) && !s.Hero.atWill(id), sp.Level+s.Up
	if !act.again {
		if level, err = s.paySlot(id); err != nil {
			return false, err
		}
	}
	up := level - sp.Level
	fits := map[string]bool{
		"quickened": quick, "empowered": sp.Dmg != "" && sp.hostile(), "heightened": sp.hostile() && sp.Save != "",
		"careful": sp.Area != "" && sp.Kind == "save", "twinned": sp.Count == 1, "seeking": sp.Kind == "attack", "extended": sp.Conc && !act.again,
	}
	used := map[string]bool{}
	for _, m := range meta {
		if used[m] = fits[m]; fits[m] {
			if !(s.Hero.is("sorcerer", 20) && s.Effects.has("sorcery") && t != nil && t.once("apotheosis")) {
				s.Uses["points"] -= rules.Options[m].Cost
			}
			s.Effects = slices.DeleteFunc(s.Effects, func(e Effect) bool { return e.ID == "meta" && e.Src == m })
		}
	}
	if used["twinned"] {
		up++
	}
	var fix func(v, sides int) int
	if used["empowered"] {
		again := max(1, sh.Mods["cha"])
		fix = func(v, sides int) int {
			if again > 0 && v <= sides/2 {
				again--
				return d(sides)
			}
			return v
		}
	}
	over := slices.Contains(s.tricks(), "overchannel") && sp.Dmg != "" && sp.hostile() && slot && !act.again && level <= 5
	if over {
		s.Effects.drop("trick")
		fix = func(_, sides int) int { return sides }
	}
	potent := sp.Level == 0 && s.Hero.is("wizard", 3)
	if t != nil {
		if sp.Bonus {
			t.Bonus = 0
		} else if !act.again || sp.Again != "free" {
			t.Action, t.Attacks = 0, 0
		}
		t.Cast = t.Cast || sp.Level > 0 && !act.again || used["quickened"]
		t.once("cast:" + id)
	}
	if sp.Conc && !act.again {
		g.endConc(s)
		s.Conc, s.Up = id, up
		if used["extended"] {
			s.Effects.add(Effect{ID: "extended", Src: s.ID, Conc: true})
		}
	}
	dc := sh.SpellDC
	if s.Effects.has("sorcery") {
		dc++
	}
	dice := sp.Dmg
	if sp.Level == 0 && !sp.Beams && sp.Dmg != "" {
		dice += strings.Repeat("+"+sp.Dmg, s.Hero.tier()-1)
	}
	dice = sp.more(dice, up)
	more := 0 // damage from the caster's own gifts
	if sp.Level == 0 && s.Hero.has("potent") {
		more += sh.SpellMod
	}
	if sp.Evoked && s.Hero.is("wizard", 10) || sp.Type != "" && slices.Contains(s.Hero.picks("affinity"), sp.Type) {
		more += sh.SpellMod
	}
	words := strings.HasPrefix(id, "power-word") && s.Hero.is("bard", 20) // Words of Creation reach one more
	friends := func(n int) (who []*Seat) {
		if !sp.Party {
			who = []*Seat{friend}
			for _, x := range g.Seats {
				if words && len(who) < 2 && x != friend && !x.Dead && x.HP < x.maxHP() && g.touches(friend, x, 2) == nil {
					who = append(who, x)
				}
			}
			return who
		}
		for _, x := range g.Seats {
			if !x.Dead && len(who) < n && g.touches(s, x, sp.Range/5) == nil {
				who = append(who, x)
			}
		}
		return who
	}

	// caught is every foe in the area, or the one target.
	caught := func(target *Foe) (foes []*Foe) {
		if target != nil {
			n := sp.Count + up // a higher slot takes more of them
			if words {
				n = 2
			}
			foes = []*Foe{target}
			for _, f := range g.Combat.living() {
				if _, err := g.aim(s, f, sh.spell(id)); err == nil && len(foes) < n && f != target && (sp.Count > 0 || words && apart(g.Combat.Spots[f.ID], g.Combat.Spots[target.ID]) <= 2) {
					foes = append(foes, f)
				}
			}
			return foes
		}
		return slices.DeleteFunc(g.Combat.living(), func(f *Foe) bool { return !area.hits(f.ID) })
	}

	// sear hurts a foe that fails its save, and half as much with half set when it does not.
	sear := func(f *Foe, dmg int, minus, half bool, kind string) {
		n, saved := dmg, f.resist(sp.Save, dc, minus)
		if saved {
			n = 0
			if half {
				n = dmg / 2
			}
		}
		switch {
		case !saved:
			g.event("", "%s fails the save and takes %d damage.", "%s gagal nahan dan kena %d damage.", f.Name, n)
		case n > 0:
			g.event("", "%s resists but still takes %d damage.", "%s berhasil nahan, tapi tetap kena %d damage.", f.Name, n)
		default:
			g.event("", "%s resists.", "%s berhasil nahan.", f.Name)
		}
		if !saved && sp.Rider != "" {
			f.Effects.add(Effect{ID: sp.Rider, Src: s.ID, Conc: sp.Conc, Once: sp.Once, DC: dc, Spell: id})
		}
		if n > 0 {
			g.hurtFoe(f, n, kind)
		}
	}

	switch sp.Kind {
	case "attack":
		a := sh.spell(id)
		if a.fix = fix; id == "true-strike" {
			if s.Hero.Level >= 5 {
				a.Dmg += "+1d6"
			}
		} else {
			a.Dmg, a.potent = dice, potent
		}
		a.seek = used["seeking"]
		if id == "sorcerous-burst" {
			a.fix = burst(sh.SpellMod, fix)
		}
		if sp.AddMod {
			a.Bonus = sh.SpellMod
		}
		if id == "eldritch-blast" {
			if s.Hero.has("agonizing") {
				a.Bonus = sh.SpellMod
			}
			if s.Hero.has("repelling") {
				a.Mastery = "push"
			}
		}
		beams, spot := 1, g.Combat.Spots[target.ID]
		if sp.Rays > 0 {
			beams = sp.Rays + up
		}
		if sp.Beams {
			beams = s.Hero.tier()
		}
		for i := range beams {
			b := a
			if i == 0 && id != "true-strike" {
				b.Bonus += more
			}
			g.strikeAgain(s, target, b)
		}
		if id == "ice-knife" {
			dmg := roll("2d6"+strings.Repeat("+1d6", up), false)
			g.event("", "The ice bursts, and shards fly around.", "Esnya pecah, dan serpihannya terbang ke mana-mana.")
			for i, f := range g.Combat.living() {
				if apart(spot, g.Combat.Spots[f.ID]) <= 1 {
					sear(f, dmg, i == 0 && used["heightened"], false, "cold")
				}
			}
			for _, x := range g.standing() {
				if apart(spot, g.Combat.Spots[x.ID]) <= 1 && !g.heroSave(x, sp.Save, dc, sp.Name, false) {
					g.event("bad", "%s takes %d damage.", "%s kena %d damage.", x.Hero.Name, g.hurtHero(x, dmg, "cold", name))
				}
			}
		}
	case "save":
		g.event("", "%s casts %s (DC %d).", "%s pakai %s (DC %d).", name, sp.Name, dc)
		dmg := rollWith(dice, false, fix) + more
		for i, f := range caught(target) {
			n, kind := dmg, sp.Type
			if id == "prismatic-spray" { // every foe gets a color of its own
				kind = []string{"fire", "acid", "lightning", "poison", "cold"}[rand.IntN(5)]
				switch sp.Rider = ""; d(8) {
				case 6:
					sp.Rider = "restrained"
				case 7:
					sp.Rider = "blinded"
				case 8:
					n *= 2
				}
			}
			sear(f, n, i == 0 && used["heightened"], sp.Half || potent, kind)
		}
		spare := 0
		if sp.Spares {
			spare = len(g.Seats)
		}
		if used["careful"] {
			spare = max(spare, 1, sh.Mods["cha"])
		}
		if sp.Evoked && s.Hero.is("wizard", 6) { // Sculpt Spells
			spare = max(spare, 1+level)
		}
		for _, x := range g.standing() {
			if area.hits(x.ID) {
				if spare > 0 {
					spare--
					continue
				}
				g.blast(x, dmg, sp.Save, dc, sp.Type, sp.Name, name)
			}
		}
	case "missile":
		n := 3 + up
		dmg := rollWith(fmt.Sprintf("%dd4+%d", n, n), false, fix) + more
		g.event("", "%s’s %d magic missiles slam into %s for %d damage.", "%[2]d panah sihir %[1]s kena %[3]s, %[4]d damage.", name, n, target.Name, dmg)
		g.hurtFoe(target, dmg, sp.Type)
	case "heal":
		extra := 0
		if slot && s.Hero.is("cleric", 3) {
			extra = 2 + level
		}
		if !sp.Flat {
			extra += sh.SpellMod
		}
		if sp.Slow {
			g.At += 10
		}
		for _, x := range friends(len(g.Seats)) {
			if sp.Slow && sp.Effect == "" { // a short rest in ten minutes, once a day
				if x.Effects.has("prayed") {
					continue
				}
				x.catchBreath()
				x.Effects.add(Effect{ID: "prayed"})
			}
			if sp.Effect == "revive" {
				x.Dead, x.Effects, extra = false, nil, 0
				if g.Combat != nil {
					g.put(x.ID, g.Combat.Spots[x.ID])
				}
			}
			switch sp.Effect {
			case "cured":
				x.Effects.drop("poisoned", "scared", "lured", "paralyzed", "stunned")
			case "regrowing":
				x.Effects.add(Effect{ID: sp.Effect})
			}
			n := roll(dice, false)
			if x.Effects.has("beacon") || s.Hero.is("cleric", 17) { // Supreme Healing
				n = rollWith(dice, false, func(_, sides int) int { return sides })
			}
			g.event("good", "%s casts %s. %s regains %d HP.", "%s pakai %s. HP %s pulih %d.", name, sp.Name, x.Hero.Name, x.heal(n+extra))
		}
		if slot && s.Hero.is("cleric", 6) && !(friend == s && !sp.Party) {
			g.event("good", "The spell heals %s too: %d HP.", "Mantranya ikut mulihin %s: %d HP.", name, s.heal(2+level))
		}
	case "ward":
		who := friends(3 + up)
		if sp.Self {
			who = []*Seat{s}
		}
		var names []string
		meal := roll("2d10", false)
		for _, x := range who {
			if sp.Effect == "feast" && !x.Effects.has("feast") {
				x.HP += meal
			}
			if sp.Effect == "aid" && !x.Effects.has("aid") {
				x.HP += 5
			}
			names = append(names, x.Hero.Name)
			switch sp.Effect {
			case "stable":
				x.Saves = [2]int{3, 0}
				continue
			case "antidote":
				x.Effects.drop("poisoned")
			case "restored":
				x.Effects.drop("poisoned", "drained", "paralyzed", "stunned", "lured")
				continue
			case "swiftfeet":
				if t != nil {
					t.Steps += sh.Speed
				}
			}
			if sp.Effect == "falselife" {
				n := roll("2d4+4", false)
				if s.Hero.has("vigor") {
					n = 12
				}
				x.Temp = max(x.Temp, n+5*up)
				continue
			}
			x.Effects.drop(sp.Effect)
			n := up
			switch sp.Effect {
			case "mirror":
				n = 3
			case "feast":
				n = meal
			}
			x.Effects.add(Effect{ID: sp.Effect, Src: s.ID, Conc: sp.Conc, DC: dc, N: n})
		}
		if t != nil {
			t.Steps += max(0, s.Sheet().Speed-sh.Speed)
		}
		g.event("good", "%s casts %s on %s.", "%s pakai %s ke %s.", name, sp.Name, strings.Join(names, ", "))
		if t != nil {
			g.guard(s)
		}
	case "control":
		g.event("", "%s casts %s (DC %d).", "%s pakai %s (DC %d).", name, sp.Name, dc)
		foes := caught(target)
		for _, f := range foes {
			switch {
			case sp.Under > 0 && f.HP > sp.Under && sp.Effect == "slain":
				g.event("", "%s is too strong to die at once, but takes %d damage.", "%s terlalu kuat buat langsung mati, tapi kena %d damage.", f.Name, g.hurtFoe(f, roll("12d12", false), sp.Type))
			case sp.Under > 0 && f.HP > sp.Under:
				g.event("", "%s is too strong for that.", "%s terlalu kuat buat itu.", f.Name)
				f.Effects.add(Effect{ID: "slowed"})
			case sp.Effect == "slain":
				g.hurtFoe(f, f.HP, "")
			case sp.Kinds != nil && !slices.Contains(sp.Kinds, f.monster().Kind):
				g.event("", "%s is no animal, so nothing happens.", "%s bukan hewan, jadi nggak ngaruh.", f.Name)
			case sp.Humanoid && !f.monster().Humanoid:
				g.event("", "%s is not humanoid, so nothing happens.", "%s bukan manusia atau sejenisnya, jadi nggak ngaruh.", f.Name)
			case sp.Save != "" && (f.resist(sp.Save, dc, f == foes[0] && used["heightened"]) || g.defies(f)):
				g.event("", "%s resists.", "%s berhasil nahan.", f.Name)
				if sp.Effect == "weakened" {
					f.Effects.add(Effect{ID: "sapped"})
				}
			case sp.Effect == "judged":
				g.judge(f)
			default:
				e := Effect{ID: sp.Effect, Src: s.ID, Conc: sp.Conc, Once: sp.Once, DC: dc, Spell: id, N: up}
				switch id {
				case "maze":
					e.Save, e.DC = "int", 20
				case "power-word-stun":
					e.Save = "con"
				case "flesh-to-stone": // N counts how often it could not resist
					e.N = 0
				}
				g.condition(f, e)
				if sp.Effect == "laughing" {
					f.Effects.add(Effect{ID: "prone"})
				}
			}
		}
	case "push":
		g.event("", "%s casts %s (DC %d).", "%s pakai %s (DC %d).", name, sp.Name, dc)
		foes := caught(nil)
		from := g.Combat.Spots[s.ID]
		slices.SortFunc(foes, func(a, b *Foe) int { // the ones behind make room first
			return apart(from, g.Combat.Spots[b.ID]) - apart(from, g.Combat.Spots[a.ID])
		})
		for i, f := range foes {
			if f.resist(sp.Save, dc, i == 0 && used["heightened"]) {
				g.event("", "%s resists.", "%s berhasil nahan.", f.Name)
			} else {
				g.push(f, from, 3)
			}
		}
	case "heat":
		target.Effects = slices.DeleteFunc(target.Effects, func(e Effect) bool { return e.ID == "heated" && e.Src == s.ID })
		target.Effects.add(Effect{ID: "heated", Src: s.ID, Conc: true})
		g.event("", "The metal on %s glows red-hot: %d damage.", "Logam di badan %s jadi merah membara: %d damage.", target.Name, g.hurtFoe(target, rollWith(dice, false, fix)+more, sp.Type))
		if target.alive() && !target.resist(sp.Save, dc, used["heightened"]) {
			target.Effects.add(Effect{ID: "sapped"})
		}
	case "spikes":
		if g.Combat.Spikes == nil {
			g.Combat.Spikes = map[string][]int{}
		}
		g.Combat.Spikes[s.ID] = area.Cells
		g.event("", "Hard thorns shoot up from the ground around %s’s foes.", "Duri keras tumbuh dari tanah di sekitar musuh %s.", name)
	case "zone":
		c := g.Combat
		c.Fields = slices.DeleteFunc(c.Fields, func(z Field) bool { return z.By == s.ID && z.Spell == id })
		c.Fields = append(c.Fields, Field{s.ID, id, area.Cells, up})
		g.event("", "%s casts %s (DC %d).", "%s pakai %s (DC %d).", name, sp.Name, dc)
		for _, f := range caught(nil) {
			if sp.Dmg != "" || sp.Effect == "prone" {
				g.burn(s, f, id, up)
			}
		}
		for _, x := range g.Seats {
			g.bathe(x)
		}
	case "time":
		g.freeze(s, d(4))
	case "step":
		g.Combat.Spots[s.ID] = area.Cells[0]
		g.event("", "%s disappears in silver mist and steps out somewhere else.", "%s ngilang di kabut perak, terus muncul di tempat lain.", name)
	case "mark":
		target.Effects.add(Effect{ID: "marked", Src: s.ID, Conc: true})
		g.event("", "%s marks %s with %s.", "%s nandain %s pakai %s.", name, target.Name, sp.Name)
		if m := target.monster(); s.Hero.is("ranger", 3) {
			none := g.tr("nothing", "nggak ada")
			g.event("", "%s knows this prey. Hurts it more: %s. Hurts it less: %s. Does nothing: %s.", "%s kenal buruan ini. Lebih sakit: %s. Kurang mempan: %s. Nggak mempan: %s.", name,
				cmp.Or(strings.Join(m.Weak, ", "), none), cmp.Or(strings.Join(m.Resist, ", "), none), cmp.Or(strings.Join(m.Immune, ", "), none))
		}
	}
	if over { // too much magic hurts, after the first time
		if n := s.Uses["burnout"]; n > 0 {
			hurt := roll(fmt.Sprintf("%dd12", (n+1)*level), false)
			g.event("bad", "Too much magic burns %s for %d damage (Overchannel).", "%s kebakar sihirnya sendiri, %d damage (Overchannel).", name, hurt)
			g.hurtHero(s, hurt, "", "")
		}
		s.Uses["burnout"]++
	}
	if sp.Level == 0 && sp.Dmg != "" && sp.hostile() && s.Hero.is("cleric", 14) && s.Hero.has("potent") {
		weak := s
		for _, x := range g.standing() {
			if x.HP+x.Temp < weak.HP+weak.Temp {
				weak = x
			}
		}
		weak.Temp = max(weak.Temp, 2*sh.Mods["wis"])
	}
	for _, e := range []string{"hidden", "invisible", "sanctuary"} { // the words give the hero away
		if e != sp.Effect && !act.again {
			s.Effects.drop(e)
		}
	}
	return false, nil
}

// judge is what a Divine Word does to a foe, by how weak it is.
func (g *Party) judge(f *Foe) {
	switch {
	case f.HP <= 20 || f.monster().Kind == "fiend":
		g.event("good", "The word sends %s out of this world.", "Kata itu ngirim %s keluar dari dunia ini.", f.Name)
		g.hurtFoe(f, f.HP, "")
	case f.HP <= 30:
		g.condition(f, Effect{ID: "stunned", Save: "cha", DC: 15})
	case f.HP <= 40:
		g.condition(f, Effect{ID: "blinded"})
	default:
		g.event("", "%s is too strong for that.", "%s terlalu kuat buat itu.", f.Name)
	}
}

// burst makes a die that shows its highest number roll again, up to a number of times.
func burst(left int, fix func(v, sides int) int) func(v, sides int) int {
	return func(v, sides int) (n int) {
		for {
			if fix != nil {
				v = fix(v, sides)
			}
			if n += v; v < sides || left <= 0 {
				return n
			}
			left--
			v = d(sides)
		}
	}
}

// heated is the foe whose metal a hero keeps hot.
func (g *Party) heated(s *Seat) string {
	for _, f := range g.Combat.living() {
		if x := f.Effects.find("heated"); x != nil && x.Src == s.ID {
			return f.ID
		}
	}
	return ""
}

// ready reports whether a hero can answer a foe with a reaction spell.
func (g *Party) ready(s *Seat, spell string) bool {
	return s.HP > 0 && !slices.Contains(s.Muted, spell) && s.Sheet().knows(spell) && s.canCast(spell) && !s.Effects.has("rage") && !s.Effects.has(idle...) && !slices.Contains(g.Combat.Reacted, s.ID)
}

func (g *Party) condition(f *Foe, e Effect) {
	f.Effects.add(e)
	g.thaw()
	g.event("", "%[1]s is %[2]s.", "%[1]s %[3]s.", f.Name, e.ID, conditionsID[e.ID])
}

// Ability is a class or species power the player can press.
type Ability struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Cost string `json:"cost"` // action, bonus or free
	Left int    `json:"left"`
	Note string `json:"note"`
	Off  string `json:"off,omitzero"` // why it cannot be used now
	On   bool   `json:"on,omitzero"`  // waiting for the next spell

	pool string // which uses it spends, when that is not its own id
}

func (g *Party) abilities(s *Seat) (out []Ability) {
	h, fight := s.Hero, g.Combat != nil
	add := func(id, name, cost string, left int, note string, a ...any) {
		out = append(out, Ability{ID: id, Name: name, Cost: cost, Left: left, Note: fmt.Sprintf(note, a...)})
	}
	off := func(when bool, why string) {
		if when {
			out[len(out)-1].Off = why
		}
	}
	// has adds a power that the hero owns a number of uses of.
	has := func(when bool, id, name, cost, note string, a ...any) {
		if left, ok := s.Uses[id]; ok && when {
			add(id, name, cost, left, note, a...)
		}
	}
	// from adds a power that shares its uses with others.
	from := func(when bool, pool, id, name, cost, note string, a ...any) {
		if left, ok := s.Uses[pool]; ok && when {
			add(id, name, cost, left, note, a...)
			out[len(out)-1].pool = pool
		}
	}
	// trick adds one that waits for the next blow.
	trick := func(id, name, note string) {
		add("trick:"+id, name, "free", 1, "%s", note)
		out[len(out)-1].On = slices.Contains(s.tricks(), id)
	}
	if fight && slices.ContainsFunc(g.Combat.Order, func(o Order) bool { return o.ID == s.ID }) {
		at, t := g.Combat.Spots[s.ID], &Turn{Bonus: 1}
		if g.Acting() == s {
			t = g.Combat.Turn
		}
		quick := func(when bool) string {
			if when && t.Bonus > 0 {
				return "bonus"
			}
			return "action"
		}
		rogue, monk := h.Cls == "rogue" && h.Level >= 2, h.Cls == "monk" && h.Level >= 2
		if s.Effects.has("grappled", "restrained") {
			add("free", "Break free", "action", 1, "Athletics or Acrobatics, so that you can walk again")
		}
		add("dash", "Dash", quick(rogue || monk || s.Effects.has("swiftfeet")), 1, "%d more squares to walk this turn", s.Sheet().Speed)
		add("disengage", "Disengage", quick(rogue || monk), 1, "Walk away from foes without being hit")
		off(t.Free, "You can already walk away freely.")
		add("dodge", "Dodge", "action", 1, "Attacks on you have disadvantage until your next turn")
		off(s.Effects.has("dodge"), "You are already dodging.")
		add("help", "Help", "action", 1, "Distract a foe next to you. A friend’s next attack on it has advantage")
		off(!g.pressed(true, at), "Stand next to a foe first.")
		add("hide", "Hide", quick(rogue), 1, "Stealth DC 15 for advantage on your next attack")
		if s.Effects.has("hidden") {
			off(true, "You are already hidden.")
		} else {
			off(!g.unseen(s), "The foes can see you. Get behind something big first.")
		}
		if g.dying(s) != nil {
			add("stabilize", "Stabilize", "action", 1, "Medicine DC 10 to keep a friend next to you from dying")
		}
		if spare, nick := g.offhand(s); spare != nil {
			cost := "bonus"
			if nick {
				cost = "free"
			}
			add("offhand", "Second weapon", cost, 1, "One more attack, with your other light weapon")
			_, err := g.nearest(s, "", *spare)
			off(err != nil, "No foe is in reach. Move closer first.")
		}
		if h.is("rogue", 3) {
			add("aim", "Steady Aim", "bonus", 1, "Advantage on your next attack, but you stay where you are")
			off(t.Walked, "You have already walked this turn.")
			off(s.Effects.has("steady"), "You are already aiming.")
		}
	}
	if sp := rules.Spells[s.Conc]; fight && sp.Again != "" {
		add("again:"+s.Conc, sp.Name, sp.Again, 1, "The spell is still going. Use it again without a spell slot")
		off(g.isTurn(s) && slices.Contains(g.Combat.Turn.Did, "cast:"+s.Conc), "You can do this once a turn, from your next turn on.")
		if sp.Area == "" {
			_, err := g.target(s, g.heated(s), s.Sheet().spell(s.Conc))
			off(err != nil, "No foe is in reach. Move closer first.")
		}
		off(sp.Kind == "heat" && g.heated(s) == "", "The foe that you heated is gone.")
	}
	for _, id := range s.Sheet().Spells {
		if sp := rules.Spells[id]; sp.Kind == "reaction" {
			add("react:"+id, "Reaction: "+sp.Name, "free", 1, "Happens by itself while this is on. It uses a spell slot")
			out[len(out)-1].On = !slices.Contains(s.Muted, id)
		}
	}
	has(fight && !s.Effects.has("rage"), "rage", "Rage", "bonus", "Resist weapon damage and hit harder")
	if fight && h.is("barbarian", 9) {
		trick("forceful", "Brutal Strike: push", "While reckless, one hit a turn gives up its advantage, does 1d10 more and pushes the foe back three squares")
		trick("hamstring", "Brutal Strike: limp", "While reckless, one hit a turn gives up its advantage, does 1d10 more and slows the foe down")
		if h.Level >= 13 {
			trick("stagger", "Brutal Strike: stagger", "While reckless, one hit a turn gives up its advantage, does more damage, and the foe resists the next thing less well")
			trick("sunder", "Brutal Strike: sunder", "While reckless, one hit a turn gives up its advantage, does more damage, and the next friend hits that foe much more easily")
		}
	}
	again := s.Uses["presence"] == 0 && s.Uses["rage"] > 0
	has(fight && !again, "presence", "Intimidating Presence", "bonus", "Foes within six squares may be too scared to come closer")
	from(fight && again && h.is("barbarian", 14), "rage", "presence", "Intimidating Presence", "bonus", "Once more, for one use of Rage")
	if fight && h.is("fighter", 9) {
		trick("m-push", "Tactical Master: push", "Your weapon pushes foes back two squares, in place of its own trick")
		trick("m-sap", "Tactical Master: sap", "Foes that you hit have disadvantage on their next attack")
		trick("m-slow", "Tactical Master: slow", "Foes that you hit walk two squares less")
	}
	if h.Cls == "barbarian" && h.Level >= 2 && fight && !s.Effects.has("reckless") {
		add("reckless", "Reckless attack", "free", 1, "Advantage on Strength attacks, but foes get it on you")
	}
	has(true, "secondwind", "Second Wind", "bonus", "Heal 1d10+%d", h.Level)
	has(fight, "surge", "Action Surge", "free", "Take another action")
	if fight && h.is("fighter", 2) {
		off(g.Acting() == s && g.Combat.Turn.Action > 0, "Use your action first.")
		off(g.Acting() == s && g.Combat.Turn.Surged, "You can do this once a turn.")
	}
	has(len(g.Seats) > 1, "inspire", "Bardic Inspiration", "bonus", "Give a friend a d%d", h.muse())
	if h.is("bard", 5) && s.Uses["inspire"] < max(1, s.Sheet().Mods["cha"]) && s.slotFor(1) > 0 {
		add("encore", "Slot to inspiration", "free", 1, "Your smallest spell slot becomes one use of Bardic Inspiration")
	}
	has(true, "layonhands", "Lay on Hands", "bonus", "%d HP in the pool", s.Uses["layonhands"])
	has(fight && !s.Effects.has("sorcery"), "sorcery", "Innate Sorcery", "bonus", "Advantage on spell attacks")
	if fight && h.is("sorcerer", 7) && s.Uses["sorcery"] == 0 && !s.Effects.has("sorcery") {
		add("resorcery", "Innate Sorcery", "bonus", s.Uses["points"]/2, "Once more, for 2 sorcery points")
		out[len(out)-1].pool = "points"
	}
	has(true, "whole", "Wholeness of Body", "bonus", "Heal 1d%d + Wisdom", h.martialDie())
	has(true, "tireless", "Tireless", "action", "1d8 + Wisdom temporary hit points")
	from(fight && h.is("paladin", 9), "channel", "abjure", "Abjure Foes", "action", "Up to %d foes may freeze in fear until they are hurt", max(1, s.Sheet().Mods["cha"]))
	has(fight && !s.Effects.has("nimbus"), "nimbus", "Holy Nimbus", "bonus", "For this fight, foes near you take %d damage each turn", s.Sheet().Prof+s.Sheet().Mods["cha"])
	has(fight, "veil", "Nature’s Veil", "bonus", "Invisible until the end of your next turn")
	has(!s.Effects.has("flying"), "wings", "Dragon Wings", "bonus", "Fly: 12 squares a turn, and rough ground does not matter")
	if h.is("sorcerer", 14) && s.Uses["wings"] == 0 && !s.Effects.has("flying") {
		add("rewings", "Dragon Wings", "bonus", s.Uses["points"]/3, "Once more, for 3 sorcery points")
		out[len(out)-1].pool = "points"
	}
	if fight && h.has("night") && !s.Effects.has("invisible") {
		add("merge", "Merge with Shadows", "bonus", 1, "Invisible until you do something")
		off(!g.gloomy(), "This works only in dark places.")
	}
	if fight && h.has("travel") {
		add("blinksteps", "Blink Steps", "free", 1, "After your action, step through the air up to six squares")
		off(g.Acting() == s && g.Combat.Turn.Action > 0, "Use your action first.")
		off(g.Acting() == s && slices.Contains(g.Combat.Turn.Did, "blinksteps"), "You can do this once a turn.")
	}
	if fight && s.Uses["hell"] > 0 {
		trick("hell", "Hurl Through Hell", "Your next hit may throw the foe through hell: 8d10 damage, and it loses a turn")
	}
	if fight && h.is("wizard", 14) {
		trick("overchannel", "Overchannel", "Your next spell from a slot of level 1 to 5 does the most damage it can. After the first time each day it hurts you too")
	}
	if h.Cls == "monk" && fight {
		add("fist", "Extra strike", "bonus", 1, "One unarmed strike")
		off(!g.pressed(true, g.Combat.Spots[s.ID]), "Stand next to a foe first.")
	}
	if fight && h.is("monk", 2) {
		blows := [][3]string{{"focus", "Flurry of Blows", "%d unarmed strikes"}}
		if h.Level >= 3 {
			blows = [][3]string{{"focus:topple", "Flurry: trip", "%d unarmed strikes that can knock a foe down"}, {"focus:push", "Flurry: push", "%d unarmed strikes that can push a foe back three squares"}, {"focus:daze", "Flurry: daze", "%d unarmed strikes. The foe cannot hit you when you walk away"}}
		}
		for _, b := range blows {
			from(true, "focus", b[0], b[1], "bonus", b[2], h.flurry())
			off(!g.pressed(true, g.Combat.Spots[s.ID]), "Stand next to a foe first.")
		}
		from(true, "focus", "patient", "Patient Defense", "bonus", "Dodge, and walk away without being hit")
		from(true, "focus", "wind", "Step of the Wind", "bonus", "Walk further, and away without being hit")
	}
	if fight && h.is("monk", 5) && s.Uses["focus"] > 0 {
		trick("stun", "Stunning Strike", "Your next hit up close may stun the foe. Uses 1 focus")
	}
	if fight && h.is("monk", 11) {
		add("fleet", "Fleet Step", "free", 1, "After a bonus action, walk your whole distance again")
		off(g.Acting() == s && g.Combat.Turn.Bonus > 0, "Use your bonus action first.")
		off(g.Acting() == s && slices.Contains(g.Combat.Turn.Did, "fleet"), "You can do this once a turn.")
	}
	if fight && h.is("monk", 17) {
		if s.Uses["focus"] >= 4 {
			trick("palm", "Quivering Palm", "Your next unarmed hit starts deadly vibrations in the foe. Uses 4 focus")
		}
		if g.quivering(s) != nil {
			add("quiver", "Quivering Palm: end it", "action", 1, "The foe that you touched takes 10d12 damage, or half if it resists")
		}
	}
	if fight && h.is("monk", 18) && !s.Effects.has("superior") {
		add("superior", "Superior Defense", "free", s.Uses["focus"]/3, "Take half damage from almost everything for this fight. Uses 3 focus")
		out[len(out)-1].pool = "focus"
	}
	if fight && h.is("rogue", 5) {
		trick("trip", "Cunning Strike: trip", "Your next Sneak Attack does 1d6 less, but may knock the foe down")
		trick("withdraw", "Cunning Strike: withdraw", "Your next Sneak Attack does 1d6 less, but you can walk away without being hit")
		if h.Level >= 9 {
			trick("stealth", "Cunning Strike: stealth", "Your next Sneak Attack does 1d6 less, but you stay hidden if nobody can see you")
		}
		if h.Level >= 14 {
			trick("daze", "Cunning Strike: daze", "Your next Sneak Attack does 2d6 less, but the foe may stand still on its next turn")
			trick("obscure", "Cunning Strike: blind", "Your next Sneak Attack does 3d6 less, but may blind the foe for a turn")
			trick("knockout", "Cunning Strike: knock out", "Your next Sneak Attack does 6d6 less, but may put the foe to sleep")
		}
	}
	if h.is("druid", 5) {
		if s.Uses["wild"] == 0 && s.slotFor(1) > 0 && (!fight || g.Combat.Turn == nil || !slices.Contains(g.Combat.Turn.Did, "regrow")) {
			add("regrow", "Slot to Wild Shape", "free", 1, "Your smallest spell slot becomes one use of Wild Shape")
		}
		if s.Uses["wild"] > 0 {
			has(true, "resurgence", "Wild Shape to slot", "free", "One use of Wild Shape becomes a level 1 spell slot")
		}
	}
	if n := s.Uses["wild"]; h.is("druid", 20) && n > 0 && s.Uses["magician"] > 0 {
		add("nature", "Nature Magician", "free", 1, "All your uses of Wild Shape become one spell slot of level %d", 2*n)
	}
	from(fight && h.Level >= 14, "wild", "grove", "Nature’s Sanctuary", "action", "Magic trees protect you and friends within three squares: +2 AC for this fight")
	has(true, "spark", "Divine Spark", "action", "Heal a friend for %dd8 + Wisdom", h.spark())
	from(fight, "spark", "sparkharm", "Divine Spark: harm", "action", "%dd8 + Wisdom damage to a foe up to six squares away", h.spark())
	if fight && h.is("cleric", 2) {
		_, err := g.nearest(s, "", sparkRange)
		off(err != nil, "No foe is in reach. Move closer first.")
		from(true, "spark", "turn", "Turn Undead", "action", "Undead within six squares may flee in fear")
		off(!slices.ContainsFunc(g.Combat.living(), func(f *Foe) bool { return f.monster().Kind == "undead" }), "There are no undead here.")
	}
	from(h.Level >= 3, "spark", "preserve", "Preserve Life", "action", "Share %d HP among badly hurt friends", 5*h.Level)
	if h.is("cleric", 3) {
		off(g.wounded(s) == nil, "Nobody near you is badly hurt.")
	}
	from(!fight, "channel", "sense", "Divine Sense", "bonus", "Feel where undead, fiends and holy things are")
	from(fight && !s.Effects.has("sacred"), "channel", "sacred", "Sacred Weapon", "free", "Add your Charisma to hit for this fight")
	if !s.Effects.has("form") {
		for _, id := range h.picks("forms") {
			m := rules.Monsters[id]
			from(true, "wild", "form:"+id, "Wild Shape: "+m.Name, "bonus", "AC %d, %d squares, %s damage", m.AC, m.Speed/5, strings.TrimSuffix(m.Attack.Dmg, "d1"))
		}
	} else {
		add("unshape", "Return to your own shape", "bonus", 1, "You can cast spells again")
	}
	from(fight && h.Level >= 3, "wild", "land", "Land’s Aid", "action", "%dd6 damage to foes in a circle, and one friend there heals %dd6", h.bloom(), h.bloom())
	for _, id := range h.picks("meta") {
		o := rules.Options[id]
		if left := s.Uses["points"] / o.Cost; fight {
			add("meta:"+id, o.Name, "free", left, "%s", o.Text)
			out[len(out)-1].On = slices.Contains(s.metas(), id)
			off(id == "quickened" && g.Combat.Turn.Cast, "Only one spell slot per turn.")
		}
	}
	if h.is("sorcerer", 2) {
		if h.Level > s.Uses["points"] && s.slotFor(1) > 0 {
			add("melt", "Slot to sorcery points", "free", 1, "Turn your smallest spell slot into points")
		}
		add("weave", "Points to spell slot", "bonus", s.Uses["points"]/2, "2 points become a level 1 spell slot")
		out[len(out)-1].pool = "points"
	}
	has(!fight && (s.slotFor(1) == 0 || h.Level >= 20), "cunning", "Magical Cunning", "action", "Half of your spell slots come back")
	if fight && s.Effects.has("dragonbreath") {
		add("exhale", "Breathe fire", "action", 1, "3d6 damage to everyone in a cone of three squares")
	}
	has(fight, "breath", "Breath weapon", "action", "%dd10 to everyone in a cone of three squares", breathDice(h))
	has(fight, "rush", "Adrenaline Rush", "bonus", "Gain temporary hit points and walk further")
	return out
}

// quivering is the foe that a monk can still finish with a thought.
func (g *Party) quivering(s *Seat) *Foe {
	for _, f := range g.Combat.living() {
		if slices.ContainsFunc(f.Effects, func(e Effect) bool { return e.ID == "quivering" && e.Src == s.ID }) {
			return f
		}
	}
	return nil
}

var sparkRange = Attack{Ranged: true, Range: 6, Long: 6}

// metas is the metamagic that waits for the next spell.
func (s *Seat) metas() (ids []string) {
	left := s.Uses["points"]
	for _, e := range s.Effects {
		if e.ID == "meta" && left >= rules.Options[e.Src].Cost {
			left -= rules.Options[e.Src].Cost
			ids = append(ids, e.Src)
		}
	}
	return ids
}

// dying is a friend next to a hero who needs help.
func (g *Party) dying(s *Seat) *Seat {
	for _, x := range g.Seats {
		if x.HP <= 0 && !x.Dead && !x.stable() && g.touches(s, x, 1) == nil {
			return x
		}
	}
	return nil
}

// offhand is the other light weapon of a hero who just attacked with one. nick is
// true when that extra attack does not take the bonus action.
func (g *Party) offhand(s *Seat) (spare *Attack, nick bool) {
	t := g.Combat.Turn
	if t == nil || t.ID != s.ID || t.Light == "" || slices.Contains(t.Did, "offhand") || s.Effects.has("form") {
		return nil, false
	}
	if _, shield := s.Hero.worn(); shield {
		return nil, false
	}
	n := 0
	for _, x := range s.Hero.Gear {
		if x.ID == t.Light {
			n++
		}
	}
	for _, a := range s.Sheet().Attacks {
		if a.ID == t.Light {
			nick = nick || a.Mastery == "nick"
		}
		if a.light && (a.ID != t.Light && spare == nil || a.ID == t.Light && n > 1) {
			b := a
			spare = &b
		}
	}
	if spare == nil {
		return nil, false
	}
	if !s.Hero.has("twoweapon") {
		spare.Bonus = min(0, spare.Bonus)
	}
	return spare, nick || spare.Mastery == "nick"
}

// The number of dice in some powers.
func breathDice(h *Hero) int { return h.tier() }
func (h *Hero) spark() int   { return upTo(map[int]int{1: 1, 7: 2, 13: 3, 18: 4}, h.Level) }
func (h *Hero) bloom() int   { return upTo(map[int]int{1: 2, 10: 3, 14: 4}, h.Level) }
func (h *Hero) blessed(dice int) int {
	if h.is("cleric", 17) {
		return 8 * dice
	}
	return roll(fmt.Sprintf("%dd8", dice), false)
}

// cures is what a paladin's touch can end.
func (h *Hero) cures() []string {
	if h.is("paladin", 14) {
		return []string{"poisoned", "paralyzed", "stunned", "scared", "lured"}
	}
	return []string{"poisoned"}
}
func (h *Hero) flurry() int { return upTo(map[int]int{1: 2, 10: 3}, h.Level) }

func (g *Party) useAbility(s *Seat, act Action) error {
	list := g.abilities(s)
	i := slices.IndexFunc(list, func(a Ability) bool { return a.ID == act.ID })
	if i < 0 {
		return bad("You cannot use that now.")
	}
	a, h, sh, n := list[i], s.Hero, s.Sheet(), s.Hero.Name
	if a.Left <= 0 {
		return bad("%s is used up. Rest to get it back.", a.Name)
	}
	if a.Off != "" {
		return bad("%s", a.Off)
	}
	if id, ok := strings.CutPrefix(a.ID, "again:"); ok {
		act.Spell, act.again = id, true
		_, err := g.cast(s, act)
		return err
	}
	friend, cost := g.ally(act.Target, s), 1
	var spare *Attack
	kind, detail, _ := strings.Cut(a.ID, ":")
	var target *Foe
	var area Area
	var err error
	switch a.ID {
	case "breath", "exhale":
		area, err = g.area(s, "cone", 0, act.At)
	case "land":
		area, err = g.area(s, "ball", 2, act.At)
	case "blinksteps":
		area, err = g.area(s, "step", 6, act.At)
	case "fist", "focus", "focus:topple", "focus:push", "focus:daze", "help":
		target, err = g.nearest(s, act.Target, sh.fist)
	case "sparkharm":
		target, err = g.nearest(s, act.Target, sparkRange)
	case "offhand":
		spare, _ = g.offhand(s)
		target, err = g.nearest(s, act.Target, *spare)
	case "weave", "resorcery":
		cost = 2
	case "rewings", "superior":
		cost = 3
	case "spark":
		err = g.touches(s, friend, 6)
	case "inspire":
		if friend == s {
			return bad("Choose a friend to inspire.")
		}
	case "layonhands":
		if cost = max(0, min(friend.maxHP()-friend.HP, a.Left)); cost == 0 && !friend.Effects.has(h.cures()...) {
			return bad("They are already at full health.")
		}
		err = g.touches(s, friend, 1)
	}
	if err != nil {
		return err
	}
	if g.Combat != nil {
		t := g.Combat.Turn
		switch a.Cost {
		case "bonus":
			if t.Bonus == 0 {
				return bad("You have used your bonus action.")
			}
			t.Bonus = 0
		case "action":
			if t.Action == 0 {
				return bad("You have used your action.")
			}
			t.Action, t.Attacks = 0, 0
		}
	}
	if pool := cmp.Or(a.pool, a.ID); kind != "meta" && kind != "trick" && s.Uses[pool] > 0 {
		s.Uses[pool] -= cost
	}
	switch kind {
	case "presence":
		dc := 8 + sh.Prof + sh.Mods["str"]
		g.event("", "%s roars at the foes (DC %d).", "%s ngeraung ke musuh (DC %d).", n, dc)
		for _, f := range g.Combat.living() {
			if apart(g.Combat.Spots[s.ID], g.Combat.Spots[f.ID]) > 6 {
				continue
			}
			if f.save("wis", dc) || g.defies(f) {
				g.event("", "%s resists.", "%s berhasil nahan.", f.Name)
			} else {
				g.condition(f, Effect{ID: "scared", Src: s.ID, DC: dc, Save: "wis"})
			}
		}
	case "nimbus":
		s.Effects.add(Effect{ID: "nimbus"})
		g.event("", "Holy light shines around %s and burns foes.", "Cahaya suci bersinar di sekitar %s dan ngebakar musuh.", n)
	case "veil":
		s.Effects.add(Effect{ID: "unseen", Once: true, N: 2})
		g.event("", "%s vanishes among the leaves.", "%s ngilang di antara dedaunan.", n)
	case "wings", "rewings":
		s.Effects.add(Effect{ID: "flying"})
		if g.Combat != nil {
			g.Combat.Turn.Steps += s.Sheet().Speed - sh.Speed
		}
		g.event("", "Dragon wings grow from %s’s back.", "Sayap naga tumbuh dari punggung %s.", n)
	case "merge":
		s.Effects.add(Effect{ID: "invisible"})
		g.event("", "%s melts into the shadows.", "%s nyatu sama bayangan.", n)
	case "blinksteps":
		g.Combat.Turn.once("blinksteps")
		g.Combat.Spots[s.ID] = area.Cells[0]
		g.event("", "%s disappears and steps out somewhere else.", "%s ngilang, terus muncul di tempat lain.", n)
	case "fleet":
		g.Combat.Turn.once("fleet")
		g.Combat.Turn.Steps += sh.Speed
	case "superior":
		s.Effects.add(Effect{ID: "superior"})
		g.event("", "%s is hard as steel now.", "Badan %s jadi sekeras baja.", n)
	case "quiver":
		f := g.quivering(s)
		f.Effects.drop("quivering")
		dmg := roll("10d12", false)
		if f.save("con", 8+sh.Prof+sh.Mods["wis"]) {
			dmg /= 2
		}
		g.event("", "%s closes a fist, and the vibrations tear at %s: %d damage.", "%s ngepalin tangan, dan getaran itu nyabik %s: %d damage.", n, f.Name, g.hurtFoe(f, dmg, "force"))
	case "nature":
		l := min(2*s.Uses["wild"], len(s.Slots))
		s.Slots[l-1]++
		s.Uses["wild"], s.Uses["magician"] = 0, 0
	case "grove":
		e := Effect{ID: "grove", Src: s.ID}
		for _, land := range h.picks("land") {
			e.Spell = upTo(rules.Options[land].Resist, h.Level)
		}
		for _, x := range g.standing() {
			if g.touches(s, x, 3) == nil {
				x.Effects.drop("grove")
				x.Effects.add(e)
			}
		}
		g.event("good", "Ghostly trees grow around %s and shield friends.", "Pohon-pohon gaib tumbuh di sekitar %s dan ngelindungin teman.", n)
	case "react":
		if a.On {
			s.Muted = append(s.Muted, detail)
		} else {
			s.Muted = slices.DeleteFunc(s.Muted, func(id string) bool { return id == detail })
		}
	case "stabilize":
		x := g.dying(s)
		if ok, _ := g.check(s, "medicine", 10, g.tr("to save %s", "buat nyelametin %s", x.Hero.Name), ""); ok {
			x.Saves = [2]int{3, 0}
			g.event("good", "%s is stable: out cold, but no longer dying.", "%s udah stabil: masih pingsan, tapi nggak sekarat lagi.", x.Hero.Name)
		}
	case "offhand":
		g.Combat.Turn.once("offhand")
		g.strike(s, target, *spare)
	case "aim":
		s.Effects.add(Effect{ID: "steady"})
		g.Combat.Turn.Steps = 0
		g.event("", "%s takes careful aim.", "%s ngebidik pelan-pelan.", n)
	case "patient":
		s.Effects.add(Effect{ID: "dodge"})
		if h.Level >= 10 {
			s.Temp = max(s.Temp, roll(fmt.Sprintf("2d%d", h.martialDie()), false))
		}
		g.Combat.Turn.Free = true
		g.event("", "%s focuses on defence.", "%s fokus bertahan dulu.", n)
	case "wind":
		g.Combat.Turn.Steps += sh.Speed
		g.Combat.Turn.Free = true
	case "sparkharm":
		dmg := roll(fmt.Sprintf("%dd8", h.spark()), false) + sh.Mods["wis"]
		if target.save("con", sh.SpellDC) {
			dmg /= 2
		}
		g.event("", "%s’s divine spark burns %s for %d damage.", "Percikan suci %s ngebakar %s, %d damage.", n, target.Name, dmg)
		g.hurtFoe(target, dmg, "radiant")
	case "turn":
		g.event("", "%s holds up a holy symbol against the undead.", "%s ngangkat simbol suci ke arah mayat hidup.", n)
		for _, f := range g.Combat.living() {
			if f.monster().Kind != "undead" || apart(g.Combat.Spots[s.ID], g.Combat.Spots[f.ID]) > 6 {
				continue
			}
			if f.save("wis", sh.SpellDC) {
				g.event("", "%s resists.", "%s berhasil nahan.", f.Name)
				continue
			}
			if h.Level >= 5 {
				g.hurtFoe(f, roll(fmt.Sprintf("%dd8", max(1, sh.Mods["wis"])), false), "radiant")
			}
			if f.alive() {
				g.condition(f, Effect{ID: "turned"})
			}
		}
	case "preserve":
		healed := map[string]int{}
		for range 5 * h.Level {
			if x := g.wounded(s); x != nil {
				healed[x.Hero.Name] += x.heal(1)
			}
		}
		for _, name := range slices.Sorted(maps.Keys(healed)) {
			g.event("good", "Holy light heals %s for %d HP.", "Cahaya suci mulihin %s, %d HP.", name, healed[name])
		}
	case "sense":
		g.event("", "%s opens their senses to undead, fiends and holy or cursed things nearby.", "%s ngerasain apa ada mayat hidup, iblis, atau benda suci dan terkutuk di sekitar sini.", n)
	case "sacred":
		s.Effects.add(Effect{ID: "sacred"})
		g.event("", "%s’s weapon shines with holy light.", "Senjata %s bersinar suci.", n)
	case "form":
		s.Effects.add(Effect{ID: "form", Src: detail})
		s.Temp = max(s.Temp, h.Level)
		if g.Combat != nil {
			g.Combat.Turn.Steps = max(0, g.Combat.Turn.Steps+s.Sheet().Speed-sh.Speed)
		}
		g.log(Entry{T: "event", Fresh: true, With: rules.Monsters[detail].Name, Text: g.tr("%s turns into an animal: %s.", "%s berubah jadi hewan: %s.", n, rules.Monsters[detail].Name)})
	case "unshape":
		s.Effects.drop("form")
		if g.Combat != nil {
			g.Combat.Turn.Steps = min(g.Combat.Turn.Steps, s.Sheet().Speed)
		}
		g.event("", "%s is back in their own shape.", "%s balik ke wujud aslinya.", n)
	case "land":
		g.event("", "Flowers and thorns burst from the ground around %s’s foes.", "Bunga dan duri tumbuh dari tanah di sekitar musuh %s.", n)
		bloom := fmt.Sprintf("%dd6", h.bloom())
		dmg := roll(bloom, false)
		for _, f := range g.Combat.living() {
			if area.hits(f.ID) {
				v := dmg
				if f.save("con", sh.SpellDC) {
					v /= 2
				}
				g.event("", "%s takes %d damage.", "%s kena %d damage.", f.Name, v)
				g.hurtFoe(f, v, "necrotic")
			}
		}
		var x *Seat
		for _, y := range g.Seats {
			if area.hits(y.ID) && (x == nil || y.maxHP()-y.HP > x.maxHP()-x.HP) {
				x = y
			}
		}
		if x != nil {
			g.event("good", "%s regains %d HP.", "HP %s pulih %d.", x.Hero.Name, x.heal(roll(bloom, false)))
		}
	case "meta":
		on := s.metas()
		s.Effects.drop("meta")
		if a.On {
			on = slices.DeleteFunc(on, func(id string) bool { return id == detail })
		} else if h.is("sorcerer", 7) && s.Effects.has("sorcery") && len(on) > 0 { // two at once
			on = append(on[len(on)-1:], detail)
		} else {
			on = []string{detail}
		}
		for _, id := range on {
			s.Effects.add(Effect{ID: "meta", Src: id})
		}
	case "trick":
		on := slices.DeleteFunc(s.tricks(), func(id string) bool { return id == detail })
		if s.Effects.drop("trick"); !a.On {
			on = append(on, detail)
		}
		for _, id := range on[max(0, len(on)-h.twists()):] {
			s.Effects.add(Effect{ID: "trick", Src: id})
		}
	case "regrow":
		if g.Combat != nil {
			g.Combat.Turn.once("regrow")
		}
		s.Slots[s.slotFor(1)-1]--
		s.Uses["wild"]++
	case "encore":
		s.Slots[s.slotFor(1)-1]--
		s.Uses["inspire"]++
	case "whole":
		g.event("good", "%s regains %d HP.", "HP %s pulih %d.", n, s.heal(max(1, d(h.martialDie())+sh.Mods["wis"])))
	case "tireless":
		s.Temp = max(s.Temp, d(8)+max(1, sh.Mods["wis"]))
	case "abjure":
		left := max(1, sh.Mods["cha"])
		g.event("", "%s fills the foes with awe (DC %d).", "%s bikin musuh gemetar (DC %d).", n, sh.SpellDC)
		for _, f := range g.Combat.living() {
			if _, seen := g.sight(g.Combat.Spots[s.ID], g.Combat.Spots[f.ID]); !seen || left == 0 || apart(g.Combat.Spots[s.ID], g.Combat.Spots[f.ID]) > 12 {
				continue
			}
			if left--; f.save("wis", sh.SpellDC) {
				g.event("", "%s resists.", "%s berhasil nahan.", f.Name)
			} else {
				g.condition(f, Effect{ID: "cowed"})
			}
		}
	case "resurgence":
		s.Uses["wild"]--
		s.Slots[0]++
	case "melt":
		l := s.slotFor(1)
		s.Slots[l-1]--
		s.Uses["points"] = min(h.Level, s.Uses["points"]+l)
	case "weave":
		s.Slots[0]++
	case "cunning":
		for l, full := range sh.Slots {
			if s.Slots[l] = max(s.Slots[l], (full+1)/2); h.Level >= 20 { // Eldritch Master
				s.Slots[l] = full
			}
		}
		g.At++
		g.event("good", "%s whispers a strange rite, and some magic returns.", "%s ngebisikin ritual aneh, dan sebagian sihirnya balik.", n)
	case "free":
		what, skill := "grappled", "athletics"
		if !s.Effects.has(what) {
			what = "restrained"
		}
		if sh.Skills["acrobatics"] > sh.Skills["athletics"] {
			skill = "acrobatics"
		}
		ok, err := g.check(s, skill, cmp.Or(s.Effects.find(what).DC, 10), g.tr("breaking free", "lepasin diri"), "")
		if err != nil {
			return err
		}
		if ok {
			s.Effects.drop(what)
			g.rise(s)
		}
	case "dash":
		g.Combat.Turn.Steps += sh.Speed
	case "disengage":
		g.Combat.Turn.Free = true
	case "dodge":
		s.Effects.add(Effect{ID: "dodge"})
		g.event("", "%s focuses on defence.", "%s fokus bertahan dulu.", n)
	case "help":
		target.Effects.add(Effect{ID: "helped", Src: s.ID})
		g.event("", "%s distracts %s, so a friend can hit it more easily.", "%s ngalihin perhatian %s, jadi temannya lebih gampang nyerang.", n, target.Name)
	case "rage":
		g.endConc(s)
		s.Effects.add(Effect{ID: "rage"})
		s.Effects.drop("scared")
		if h.Level >= 7 && g.Combat != nil { // Instinctive Pounce
			g.Combat.Turn.Steps += sh.Speed / 2
		}
		g.event("", "%s flies into a rage!", "%s ngamuk!", n)
	case "reckless":
		s.Effects.add(Effect{ID: "reckless"})
		g.event("", "%s throws caution away.", "%s nyerang tanpa pikir panjang.", n)
	case "secondwind":
		g.event("good", "%s catches a second wind and regains %d HP.", "%s ngumpulin tenaga lagi dan pulih %d HP.", n, s.heal(d(10)+h.Level))
		if g.Combat != nil && h.Level >= 5 { // Tactical Shift
			g.Combat.Turn.Steps, g.Combat.Turn.Free = g.Combat.Turn.Steps+sh.Speed/2, true
		}
	case "surge":
		g.Combat.Turn.Action, g.Combat.Turn.Attacks, g.Combat.Turn.Surged = 1, 0, true
		g.event("", "%s surges into another action!", "%s masih kuat buat satu aksi lagi!", n)
	case "inspire":
		friend.Inspired, friend.Muse = true, h.muse()
		g.event("good", "%s inspires %s with a d%d.", "%s nyemangatin %s, dapet bonus d%d.", n, friend.Hero.Name, friend.Muse)
	case "layonhands":
		g.event("good", "%s lays on hands. %s regains %d HP.", "%s nyembuhin pakai sentuhan. HP %s pulih %d.", n, friend.Hero.Name, friend.heal(cost))
		for _, id := range h.cures() {
			if friend.Effects.has(id) && s.Uses["layonhands"] >= 5 {
				s.Uses["layonhands"] -= 5
				friend.Effects.drop(id)
				g.event("good", "The touch also frees %s from what ailed them.", "Sentuhan itu juga ngilangin gangguan di badan %s.", friend.Hero.Name)
			}
		}
	case "sorcery", "resorcery":
		s.Effects.add(Effect{ID: "sorcery"})
		g.event("", "Magic crackles around %s.", "Sihir meletup-letup di sekitar %s.", n)
	case "fist", "focus":
		blows := map[string]int{"fist": 1, "focus": h.flurry()}[kind]
		for range blows {
			fist := sh.fist
			fist.rider = map[string]string{"daze": "addled", "topple": "trip", "push": "shove"}[detail]
			g.strikeAgain(s, target, fist)
		}
	case "spark":
		g.event("good", "%s channels a divine spark. %s regains %d HP.", "%s ngasih percikan suci. HP %s pulih %d.", n, friend.Hero.Name, friend.heal(h.blessed(h.spark())+sh.Mods["wis"]))
	case "hide":
		if ok, _ := g.check(s, "stealth", 15, g.tr("to hide", "buat sembunyi"), ""); ok {
			s.Effects.add(Effect{ID: "hidden"})
		}
	case "breath", "exhale":
		dmg, dc, kind := roll(fmt.Sprintf("%dd10", breathDice(h)), false), 8+sh.Mods["con"]+sh.Prof, sh.Breath
		if a.ID == "exhale" {
			dmg, dc, kind = roll("3d6", false), s.Effects.find("dragonbreath").DC, "fire"
		}
		g.event("fight", "%s breathes %s!", "%[1]s nyemburin napas naga!", n, kind)
		for _, x := range g.standing() {
			if area.hits(x.ID) {
				g.blast(x, dmg, "dex", dc, kind, a.Name, n)
			}
		}
		for _, f := range g.Combat.living() {
			if !area.hits(f.ID) {
				continue
			}
			v := dmg
			if f.save("dex", dc) {
				v /= 2
			}
			g.event("", "%s takes %d damage.", "%s kena %d damage.", f.Name, v)
			g.hurtFoe(f, v, kind)
		}
	case "rush":
		s.Temp = max(s.Temp, sh.Prof)
		g.Combat.Turn.Steps += sh.Speed
		g.event("", "%s rushes with adrenaline and gains %d temporary HP.", "Adrenalin %s naik, dapet %d HP sementara.", n, sh.Prof)
	}
	return nil
}

// wounded is the worst hurt hero below half of their HP and close enough for Preserve Life.
func (g *Party) wounded(s *Seat) (worst *Seat) {
	for _, x := range g.Seats {
		if !x.Dead && x.HP < x.maxHP()/2 && g.touches(s, x, 6) == nil && (worst == nil || x.HP < worst.HP) {
			worst = x
		}
	}
	return worst
}

func (g *Party) drinkPotion(s *Seat, target string) error {
	if s.Hero.Potions <= 0 {
		return bad("No healing potions left.")
	}
	x := g.ally(target, s)
	if err := g.touches(s, x, 1); err != nil {
		return err
	}
	if g.Combat != nil {
		if g.Combat.Turn.Bonus == 0 {
			return bad("You have used your bonus action.")
		}
		g.Combat.Turn.Bonus = 0
	}
	s.Hero.Potions--
	n := x.heal(roll("2d4+2", false))
	if x == s {
		g.event("good", "%s drinks a healing potion and regains %d HP.", "%s minum ramuan penyembuh dan pulih %d HP.", s.Hero.Name, n)
	} else {
		g.event("good", "%s gives %s a healing potion. They regain %d HP.", "%s ngasih %s ramuan penyembuh, pulih %d HP.", s.Hero.Name, x.Hero.Name, n)
	}
	return nil
}

// heroAct plays a button press. ended means the turn passed and there is
// something to narrate; story means the narrator decides what a spell does.
func (g *Party) heroAct(s *Seat, act Action) (ended, story bool, err error) {
	if act.Type == "inspiration" {
		if !s.Inspiration {
			return false, false, bad("No Heroic Inspiration right now.")
		}
		s.Armed = !s.Armed
		return false, false, nil
	}
	if act.Type == "dice" {
		s.Manual = act.Manual
		return false, false, nil
	}
	if act.Type == "choose" {
		if g.Combat != nil {
			return false, false, bad("Not in the middle of a fight.")
		}
		old := s.Hero.picks(act.ID)
		err := s.Hero.Choose(act.ID, act.Picks, s.Rested)
		if err == nil && slices.Contains(gifts, act.ID) { // the free casts move along
			for i, id := range old {
				if s.Free[id] > 0 {
					s.Free[id]--
					s.Free[act.Picks[i]]++
				}
			}
		}
		return false, false, err
	}
	if s.HP <= 0 {
		return false, false, bad("%s is unconscious.", s.Hero.Name)
	}
	c := g.Combat
	if act.Type == "end" && c == nil && g.Acting() != nil {
		if !g.isTurn(s) {
			return false, false, bad("Wait for your turn.")
		}
		g.pass()
		return false, false, nil
	}
	if c != nil && !g.isTurn(s) {
		return false, false, bad("Wait for your turn.")
	}
	switch act.Type {
	case "potion":
		err = g.drinkPotion(s, act.Target)
	case "ability":
		err = g.useAbility(s, act)
	case "buy", "sell":
		err = g.trade(s, act)
	case "equip":
		err = g.equip(s, act.Item)
	case "give":
		err = g.give(s, act)
	case "cast":
		story, err = g.cast(s, act)
	case "attack", "walk", "end":
		if c == nil {
			return false, false, bad("There is no fight right now.")
		}
		switch act.Type {
		case "attack":
			err = g.attack(s, act)
		case "walk":
			if act.At == nil {
				return false, false, bad("You cannot get to that square now.")
			}
			err = g.move(s, *act.At)
		case "end":
			g.endTurn()
			return true, false, nil
		}
	default:
		err = bad("Unknown action.")
	}
	if err != nil || story || c == nil {
		return false, story, err
	}
	if g.over() {
		return true, false, nil
	}
	g.loosen()
	if s.HP <= 0 || !g.moreToDo(s) {
		g.endTurn()
		return true, false, nil
	}
	return false, false, nil
}

func (g *Party) attack(s *Seat, act Action) error {
	t, sh := g.Combat.Turn, s.Sheet()
	if grips[act.Weapon] != "" {
		return g.grip(s, act)
	}
	a := sh.Attacks[max(0, slices.IndexFunc(sh.Attacks, func(a Attack) bool { return a.ID == act.Weapon }))]
	if t.Action == 0 && t.Attacks == 0 {
		return bad("You have used your action.")
	}
	f, err := g.target(s, act.Target, a)
	if err != nil {
		return err
	}
	if sp := rules.Spells[act.Spell]; act.Smite && act.Spell != "" {
		switch {
		case sp.Kind != "smite" || !sh.knows(act.Spell):
			return bad("Your hero does not know that spell.")
		case s.Effects.has("rage"):
			return bad("You are too angry to cast spells.")
		case !s.canCast(act.Spell):
			return bad("No spell slots left to smite.")
		case t.Bonus == 0:
			return bad("You have used your bonus action.")
		case t.Cast && s.Free[act.Spell] == 0:
			return bad("Only one spell slot per turn.")
		case a.Ranged && act.Spell != "ensnaring-strike":
			return bad("This needs a weapon for close combat.")
		}
		if a.with = act.Spell; s.Free[act.Spell] == 0 {
			a.up = s.slotFor(sp.Level) - sp.Level
		}
	} else if act.Smite {
		if s.Hero.Cls != "paladin" || s.Hero.Level < 2 {
			return bad("Divine Smite comes at paladin level 2.")
		}
		if t.Bonus == 0 {
			return bad("You have used your bonus action.")
		}
		if a.Ranged {
			return bad("Divine Smite needs a weapon for close combat.")
		}
		if a.smite = s.slotFor(1); s.Uses["smite"] > 0 {
			a.smite = 1
		} else if a.smite == 0 {
			return bad("No spell slots left to smite.")
		}
	}
	if a.loading && t.Attacks > 0 && slices.Contains(t.Did, "loaded") {
		return bad("This weapon fires only once per action.")
	}
	t.attack(sh)
	if a.loading {
		t.once("loaded")
	}
	spot := g.Combat.Spots[f.ID]
	if a.light {
		t.Light = a.ID
	}
	if hit := g.strike(s, f, a); hit && a.with != "" {
		s.paySlot(a.with)
		t.Bonus, t.Cast = 0, true
	} else if hit && a.smite > 0 {
		if t.Bonus = 0; s.Uses["smite"] > 0 {
			s.Uses["smite"]--
		} else {
			s.Slots[a.smite-1]--
		}
	}
	if a.ID == "unarmed" && f.alive() && s.Hero.grappler() && !f.held(s) && t.once("grab") {
		g.hold(s, f, "grab")
	}
	if s.Hero.has("horde") {
		if x := g.beyond(s, f, spot, a); x != nil && t.once("horde") {
			a.smite, a.with = 0, ""
			g.strike(s, x, a)
		}
	}
	return nil
}

// attack uses one attack of the action.
func (t *Turn) attack(sh *Sheet) {
	if t.Attacks == 0 {
		t.Action, t.Attacks = 0, sh.AttacksPerTurn
		t.Did = slices.DeleteFunc(t.Did, func(x string) bool { return x == "loaded" })
	}
	t.Attacks--
}

// grips are the things to do with bare hands in place of an attack.
var grips = map[string]string{"grab": "Grab", "shove": "Shove", "trip": "Trip"}

func (g *Party) grip(s *Seat, act Action) error {
	t, sh := g.Combat.Turn, s.Sheet()
	if t.Action == 0 && t.Attacks == 0 {
		return bad("You have used your action.")
	}
	if s.Effects.has("form") {
		return bad("Animals cannot do that. Return to your own shape first.")
	}
	f, err := g.target(s, act.Target, sh.fist)
	if err != nil {
		return err
	}
	if act.Weapon == "grab" && f.held(s) {
		return bad("You already hold that foe.")
	}
	t.attack(sh)
	s.Effects.drop("hidden", "steady", "invisible", "sanctuary")
	g.hold(s, f, act.Weapon)
	return nil
}

// hold grabs, shoves or trips a foe that fails its save.
func (g *Party) hold(s *Seat, f *Foe, how string) {
	sh := s.Sheet()
	dc := 8 + sh.Mods["str"] + sh.Prof
	if f.resist(f.wriggle(), dc, false) {
		g.event("", "%s grabs at %s, but it slips away.", "%s nyoba megang %s, tapi lolos.", s.Hero.Name, f.Name)
		return
	}
	switch how {
	case "grab":
		f.Effects.add(Effect{ID: "grappled", Src: s.ID, DC: dc})
		g.event("", "%s grabs %s and holds on.", "%s megangin %s erat-erat.", s.Hero.Name, f.Name)
	case "trip":
		f.Effects.add(Effect{ID: "prone"})
		g.event("", "%s is knocked prone.", "%s jatuh telentang.", f.Name)
	case "shove":
		g.push(f, g.Combat.Spots[s.ID], 1)
	}
}

// held reports whether a hero has this foe in their grip.
func (f *Foe) held(s *Seat) bool {
	return slices.ContainsFunc(f.Effects, func(e Effect) bool { return e.ID == "grappled" && e.Src == s.ID })
}

// wriggle is the ability that a foe uses against a grip.
func (f *Foe) wriggle() string {
	if a := f.monster().Abilities; a[1] > a[0] {
		return "dex"
	}
	return "str"
}

// moreToDo reports whether the hero still has something useful to press this turn.
func (g *Party) moreToDo(s *Seat) bool {
	t, sh := g.Combat.Turn, s.Sheet()
	if t.Action > 0 || t.Attacks > 0 || g.steps(s) > 0 {
		return true
	}
	for _, a := range g.abilities(s) {
		if a.Left > 0 && a.Off == "" && (a.ID == "surge" || a.ID == "fleet" || a.ID == "blinksteps" || a.ID == "offhand" && a.Cost == "free" || (t.Bonus > 0 && a.Cost == "bonus" && !slices.Contains([]string{"secondwind", "unshape", "weave", "whole", "wings", "rewings", "merge"}, a.ID))) {
			return true
		}
	}
	if t.Bonus == 0 {
		return false
	}
	if s.Hero.Potions > 0 && s.HP < sh.HPMax/2 {
		return true
	}
	hurt := slices.ContainsFunc(g.Seats, func(x *Seat) bool { return !x.Dead && x.HP < x.Sheet().HPMax })
	return !t.Cast && slices.ContainsFunc(sh.Spells, func(id string) bool {
		sp := rules.Spells[id]
		return sp.Bonus && sp.Kind != "smite" && !s.Effects.has(sp.Effect) && s.canCast(id) && (sp.Kind != "heal" || hurt) && !(sp.Conc && s.Conc == id)
	})
}

/* ---------- between fights ---------- */

func (g *Party) rest(long bool) error {
	if g.Combat != nil {
		return bad("No resting in the middle of a fight.")
	}
	if g.behind() != nil {
		return errAhead
	}
	if long {
		if tired := g.Walked >= dayWalk; !tired && g.Rests.Long >= 2 {
			return bad("There is no time for another long rest in this adventure.")
		} else if !tired {
			g.Rests.Long++
		}
		g.sleep()
		g.event("good", "The party takes a long rest. Everything is restored.", "Kalian istirahat semalaman. Semuanya pulih.")
		return nil
	}
	if g.Rests.Short >= 3 {
		return bad("The party has rested enough. Press on, or take a long rest.")
	}
	g.Rests.Short++
	g.At += 60
	for _, s := range g.Seats {
		if !s.Dead {
			g.endConc(s)
			s.catchBreath()
		}
	}
	g.event("good", "The party takes a short rest and patches up.", "Kalian istirahat sebentar sambil ngobatin luka.")
	return nil
}

// catchBreath is what a short rest does for a hero. Spells that last an hour have run out by then.
func (s *Seat) catchBreath() {
	s.Effects.drop("form", "barkskin", "magicweapon", "antidote", "bond", "flying", "glib")
	delete(s.Uses, "defiant")
	sh, c, n := s.Sheet(), rules.Classes[s.Hero.Cls], (s.Hero.Level+1)/2
	// Hit dice go in while a whole one is likely to be of use.
	for typical := max(1, c.HD/2+1+sh.Mods["con"]); s.Uses["dice"] > 0 && s.maxHP()-s.HP >= min(typical, (s.maxHP()+1)/2); s.Uses["dice"]-- {
		s.heal(max(1, d(c.HD)+sh.Mods["con"]))
	}
	full := freshUses(s.Hero, sh)
	for _, k := range []string{"rage", "secondwind", "spark", "channel", "wild", "fate", "stroke"} {
		if full[k] > 0 {
			s.Uses[k] = min(full[k], s.Uses[k]+1)
		}
	}
	for _, k := range []string{"surge", "focus", "inspire"} {
		if full[k] > 0 && (k != "inspire" || s.Hero.Level >= 5) {
			s.Uses[k] = full[k]
		}
	}
	if s.Uses["restoration"] > 0 && s.Uses["points"] < full["points"] {
		s.Uses["restoration"] = 0
		s.Uses["points"] = min(full["points"], s.Uses["points"]+s.Hero.Level/2)
	}
	for _, id := range s.Hero.picks("signature") {
		s.Free[id] = max(s.Free[id], sh.Free[id])
	}
	if c.Pact {
		s.Slots = slices.Clone(sh.Slots)
	}
	if s.Uses["recovery"] > 0 {
		s.Uses["recovery"] = 0
		for l := min(n, 5, len(s.Slots)); l >= 1; l-- {
			for n >= l && s.Slots[l-1] < sh.Slots[l-1] {
				s.Slots[l-1]++
				n -= l
			}
		}
	}
}

func (g *Party) reachable() []string {
	if g.Combat != nil {
		return nil
	}
	return g.here().Links
}

// prepared is the encounter written for this place, scaled to the party.
func (g *Party) prepared() (foes []Group) {
	p, top := g.here(), 0
	// Whoever arrives while friends are fighting here joins their fight instead of starting it again.
	if slices.Contains(g.Cleared, p.ID) || slices.ContainsFunc(g.Parties, func(o *Party) bool { return o != g && o.spot() == g.spot() && o.Combat != nil }) {
		return nil
	}
	for _, s := range g.Seats {
		top = max(top, s.Hero.Level)
	}
	extra := max(0, len(g.Seats)-1+max(0, top-g.Adventure.Level)/2)
	for _, f := range p.Foes {
		if f.Count = min(6, f.Count+f.PerHero*Num(extra)); f.Count > 0 {
			foes = append(foes, f)
		}
	}
	return foes
}

// claim hands out the treasure of this place, once.
func (g *Party) claim() bool {
	p, n := g.here(), len(g.Seats)
	if !g.treasure() {
		return false
	}
	g.Done = append(g.Done, "loot:"+p.ID)
	for i, s := range g.Seats {
		s.Hero.Gold += (int(p.Loot.Gold) + n - 1) / n
		s.Hero.Potions += int(p.Loot.Potions) / n
		if i < int(p.Loot.Potions)%n {
			s.Hero.Potions++
		}
	}
	if p.Loot.Item != "" {
		g.Seats[0].Hero.receive(p.Loot.Item, "")
	}
	g.event("good", "Found: %s.", "Dapet: %s.", p.Loot.list(g.Game))
	return true
}

func (g *Party) treasure() bool {
	p := g.here()
	return p.Loot != Loot{} && !slices.Contains(g.Done, "loot:"+p.ID)
}

func (g *Party) finish(victory bool, epilogue string) {
	if g.Status != "playing" {
		return
	}
	for _, p := range g.Parties {
		if p.Combat != nil {
			p.endFight()
		}
	}
	g.Epilogue = cut(epilogue, 400)
	if !victory {
		g.Status = "lost"
		g.announce("bad", "The adventure ends here. Your heroes live to try another.", "Petualangan berakhir di sini. Pahlawan kalian selamat untuk mencoba yang lain.")
		return
	}
	g.Status = "won"
	r := g.Adventure.Reward
	g.announce("good", "Adventure complete! Everyone earns %d XP and %d gold.", "Petualangan selesai! Semua mendapat %d XP dan %d emas.", r.XP, r.Gold)
	for _, p := range g.Parties {
		for _, s := range p.Seats {
			s.Hero.Gold += r.Gold
			s.Hero.Victories++
		}
		p.giveXP(r.XP)
	}
}

// Leave takes a player out of the party. The caller keeps the last one from leaving.
func (g *Party) Leave(s *Seat) {
	acting := g.isTurn(s)
	if acting {
		g.pass()
	}
	g.endConc(s)
	g.Seats = slices.DeleteFunc(g.Seats, func(x *Seat) bool { return x == s })
	g.announce("", "%s leaves the party.", "%s udah nggak ikut main lagi.", s.Hero.Name)
	if len(g.Seats) == 0 {
		g.Parties = slices.DeleteFunc(g.Parties, func(p *Party) bool { return p == g })
		return
	}
	if c := g.Combat; c != nil {
		delete(c.Spots, s.ID)
		for i := len(c.Order) - 1; i >= 0; i-- {
			if c.Order[i].ID == s.ID {
				c.Order = slices.Delete(c.Order, i, i+1)
				if i <= c.At {
					c.At--
				}
			}
		}
		if acting {
			g.endTurn()
		}
	}
}
