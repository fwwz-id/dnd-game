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
}

type Effects []Effect

func (e Effects) has(ids ...string) bool {
	return slices.ContainsFunc(e, func(x Effect) bool { return slices.Contains(ids, x.ID) })
}

func (e *Effects) add(x Effect) { *e = append(*e, x) }

func (e *Effects) drop(ids ...string) {
	*e = slices.DeleteFunc(*e, func(x Effect) bool { return slices.Contains(ids, x.ID) })
}

var helpless = []string{"stunned", "paralyzed", "asleep"}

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
	Saves       [2]int         `json:"saves"` // death saves: good, bad
	Dead        bool           `json:"dead"`
	Inspiration bool           `json:"inspiration"`
	Armed       bool           `json:"armed"`    // will use Heroic Inspiration on the next roll
	Inspired    bool           `json:"inspired"` // holds a bardic d6
	Manual      bool           `json:"manual"`   // taps to roll their own dice
}

type Foe struct {
	ID      string  `json:"id"`
	Type    string  `json:"type"`
	Name    string  `json:"name"`
	HP      int     `json:"hp"`
	Max     int     `json:"max"`
	Effects Effects `json:"effects"`
	Breath  bool    `json:"breath"`
	Fled    bool    `json:"fled"`
}

func (f *Foe) alive() bool       { return f.HP > 0 && !f.Fled }
func (f *Foe) monster() *Monster { m := rules.Monsters[f.Type]; return &m }

// Turn is what the acting hero has left.
type Turn struct {
	ID      string `json:"id"`
	Action  int    `json:"action"`
	Bonus   int    `json:"bonus"`
	Attacks int    `json:"attacks"`
	Sneak   bool   `json:"sneak"`
	Cast    bool   `json:"cast"`
	Savage  bool   `json:"savage"`
	Giant   bool   `json:"giant"`
}

type Order struct {
	ID   string `json:"id"`
	Hero bool   `json:"hero"`
	Init int    `json:"init"`
}

type Combat struct {
	Foes  []*Foe  `json:"foes"`
	Order []Order `json:"order"`
	At    int     `json:"at"`
	Round int     `json:"round"`
	Turn  *Turn   `json:"turn"`
}

func (c *Combat) living() (foes []*Foe) {
	for _, f := range c.Foes {
		if f.alive() {
			foes = append(foes, f)
		}
	}
	return foes
}

// group is the target and the next foes standing, up to n.
func (c *Combat) group(target *Foe, n int) []*Foe {
	foes := []*Foe{target}
	for _, f := range c.living() {
		if f != target {
			foes = append(foes, f)
		}
	}
	return foes[:min(n, len(foes))]
}

// Entry is one line of the story log. T is event, roll, say, narration or error.
type Entry struct {
	ID    int    `json:"id"`
	T     string `json:"t"`
	Text  string `json:"text"`
	Who   string `json:"who,omitzero"`
	Tone  string `json:"tone,omitzero"`
	Fresh bool   `json:"fresh,omitzero"` // the narrator has not told it yet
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

type Game struct {
	Code      string     `json:"code"`
	Title     string     `json:"title"`
	Adventure *Adventure `json:"adventure"`
	Lang      string     `json:"lang"`
	Seats     []*Seat    `json:"seats"`
	Place     string     `json:"place"`
	Seen      []string   `json:"seen"`
	Cleared   []string   `json:"cleared"`
	Done      []string   `json:"done"`
	Notes     []string   `json:"notes"`
	Log       []*Entry   `json:"log"`
	Seq       int        `json:"seq"`
	Combat    *Combat    `json:"combat"`
	Next      string     `json:"next"` // the seat to act outside fights, see Acting
	Roll      *Waiting   `json:"roll"`
	Status    string     `json:"status"` // playing, won or lost
	Epilogue  string     `json:"epilogue"`
	Options   []string   `json:"options"`
	Stuck     bool       `json:"stuck"` // the last narration failed
	Busy      bool       `json:"busy"`
	Rests     struct {
		Short int `json:"short"`
		Long  int `json:"long"`
	} `json:"rests"`
	Updated int64 `json:"updated"` // milliseconds

	// Wait holds a roll until its player taps, and reports false when they did not in time.
	Wait   func() bool `json:"-"`
	roller *Seat       // who may tap during this action
}

func NewGame(code string, a *Adventure, lang string, seat *Seat) *Game {
	start := a.Places[0].ID
	return &Game{Code: code, Title: a.Title, Adventure: a, Lang: lang, Seats: []*Seat{seat}, Place: start, Seen: []string{start}, Status: "playing", Updated: time.Now().UnixMilli()}
}

func NewSeat(h *Hero, id, player string) *Seat {
	s := &Seat{ID: id, Player: player, Hero: h, Inspiration: rules.Species[h.Species].Inspiration}
	s.restore()
	return s
}

// restore gives everything back, as after a long rest.
func (s *Seat) restore() {
	s.Effects, s.Conc, s.Saves, s.Dead = nil, "", [2]int{}, false
	sh := s.Sheet()
	s.HP, s.Slots, s.Free, s.Uses = sh.HPMax, slices.Clone(sh.Slots), maps.Clone(sh.Free), freshUses(s.Hero, sh)
}

func freshUses(h *Hero, s *Sheet) map[string]int {
	u := map[string]int{}
	switch h.Cls {
	case "barbarian":
		u["rage"] = 2
		if h.Level >= 3 {
			u["rage"] = 3
		}
	case "fighter":
		u["secondwind"] = 2
		if h.Level >= 4 {
			u["secondwind"] = 3
		}
		if h.Level >= 2 {
			u["surge"] = 1
		}
	case "bard":
		u["inspire"] = max(1, s.Mods["cha"])
	case "paladin":
		u["layonhands"] = 5 * h.Level
	case "sorcerer":
		u["sorcery"] = 2
	case "wizard":
		u["recovery"] = 1
	case "monk":
		if h.Level >= 2 {
			u["focus"] = h.Level
		}
	case "cleric":
		if h.Level >= 2 {
			u["spark"] = 2
		}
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
	return n
}

func (g *Game) Seat(id string) (*Seat, error) {
	for _, s := range g.Seats {
		if s.ID == id {
			return s, nil
		}
	}
	return nil, bad("You are not in this game.")
}

func (g *Game) place(id string) *Place { return g.Adventure.place(id) }
func (g *Game) here() *Place           { return g.place(g.Place) }

func (g *Game) standing() (up []*Seat) {
	for _, s := range g.Seats {
		if s.HP > 0 && !s.Dead {
			up = append(up, s)
		}
	}
	return up
}

// Acting is the hero whose turn it is. Outside fights it is nil when there is nobody to take turns with.
func (g *Game) Acting() *Seat {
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

func (g *Game) isTurn(s *Seat) bool {
	now := g.Acting()
	return now == s || now == nil && g.Combat == nil
}

// pass gives the turn to the next hero, outside fights.
func (g *Game) pass() {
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

func (g *Game) event(tone, en, id string, a ...any) {
	g.log(Entry{T: "event", Tone: tone, Fresh: true, Text: g.tr(en, id, a...)})
}

/* ---------- dice ---------- */

func d(sides int) int { return 1 + rand.IntN(max(1, sides)) }

var diceExpr = regexp.MustCompile(`([+-]?)(?:(\d+)d(\d+)|(\d+))`)

// roll adds up dice such as "2d6+3". A critical hit rolls every die twice.
func roll(expr string, crit bool) int {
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
				n += d(sides)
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
func (g *Game) roll(s *Seat, w Waiting, plus, minus bool) *Roll {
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

func result(ok bool) string {
	if ok {
		return "success"
	}
	return "failure"
}

func (g *Game) check(s *Seat, skill string, dc int, why, mode string) (bool, error) {
	sh, ability, label, bonus := s.Sheet(), skill, "", 0
	if sk, ok := rules.Skills[skill]; ok {
		label, ability, bonus = sk[0], sk[1], sh.Skills[skill]
	} else if label = rules.Abilities[skill]; label != "" {
		bonus = sh.Mods[skill]
	} else {
		return false, bad("Unknown skill or ability: %s", skill)
	}
	r := g.roll(s, Waiting{Label: label, Why: why, Bonus: bonus, DC: clamp(dc, 5, 30)}, mode == "advantage" || (s.Effects.has("rage") && ability == "str"), mode == "disadvantage" || s.Effects.has("poisoned"))
	extra := ""
	if r.Total < r.DC && s.Inspired {
		b := d(6)
		r.Total, r.Bonus, s.Inspired = r.Total+b, r.Bonus+b, false
		extra = fmt.Sprintf(" with a bardic d6 (%d)", b)
	}
	r.OK = r.Total >= r.DC
	// Players see the numbers as a card. The text of a roll is only for the narrator, so it stays in English.
	g.log(Entry{T: "roll", Fresh: true, Who: s.Hero.Name, Roll: r, Text: fmt.Sprintf("%s rolls %s%s: %d against DC %d, %s.", s.Hero.Name, label, extra, r.Total, r.DC, result(r.OK))})
	return r.OK, nil
}

func (g *Game) heroSave(s *Seat, ability string, dc int, why string, quiet bool) bool {
	mental := ability == "int" || ability == "wis" || ability == "cha"
	plus := (rules.Species[s.Hero.Species].MentalSaves && mental) || (ability == "dex" && (s.Effects.has("dodge") || (s.Hero.Cls == "barbarian" && s.Hero.Level >= 2))) || (ability == "str" && s.Effects.has("rage"))
	minus, w := ability == "dex" && s.Effects.has("restrained"), Waiting{Label: rules.Abilities[ability] + " save", Why: why, Bonus: s.Sheet().Saves[ability] + s.blessing(), DC: dc}
	var r *Roll
	if quiet {
		r = s.roll(w.Bonus, plus, minus)
	} else {
		r = g.roll(s, w, plus, minus)
	}
	r.OK = r.Total >= dc && !((ability == "str" || ability == "dex") && s.Effects.has(helpless...))
	if !quiet {
		g.log(Entry{T: "roll", Fresh: true, Who: s.Hero.Name, Roll: r, Text: fmt.Sprintf("%s makes a %s: %d against DC %d, %s.", s.Hero.Name, r.Label, r.Total, dc, result(r.OK))})
	}
	return r.OK
}

func (f *Foe) save(ability string, dc int) bool {
	if (ability == "str" || ability == "dex") && f.Effects.has(helpless...) {
		return false
	}
	return d20(mod(f.monster().Abilities[slices.Index(AbilityKeys, ability)]), false, ability == "dex" && f.Effects.has("restrained"), false).Total >= dc
}

/* ---------- hit points ---------- */

func (g *Game) hurtHero(s *Seat, amount int, kind, source string) int {
	if s.Dead || amount <= 0 {
		return 0
	}
	sh := s.Sheet()
	if slices.Contains(sh.Resist, kind) || (s.Effects.has("rage") && slices.Contains([]string{"bludgeoning", "piercing", "slashing"}, kind)) {
		amount /= 2
	}
	if sh.Giant == "stone" && s.Uses["giant"] > 0 && amount >= 5 && s.HP > 0 {
		s.Uses["giant"]--
		b := max(0, d(12)+sh.Mods["con"])
		amount = max(0, amount-b)
		g.event("", "%s’s skin turns to stone and shrugs off %d damage.", "Kulit %s mengeras seperti batu dan menahan %d kerusakan.", s.Hero.Name, b)
	}
	if s.HP <= 0 {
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
	if s.HP == 0 && s.Uses["relentless"] > 0 {
		s.Uses["relentless"] = 0
		s.HP = 1
		g.event("", "%s refuses to fall and stays up with 1 HP.", "%s menolak tumbang dan bertahan dengan 1 HP.", s.Hero.Name)
	}
	if s.HP == 0 {
		s.Saves = [2]int{}
		g.endConc(s)
		s.Effects.drop("rage", "dodge")
		if source != "" {
			g.event("bad", "%s falls unconscious to %s.", "%s pingsan karena %s.", s.Hero.Name, source)
		} else {
			g.event("bad", "%s falls unconscious.", "%s pingsan.", s.Hero.Name)
		}
	} else if s.Conc != "" && !g.heroSave(s, "con", max(10, amount/2), "", true) {
		g.event("", "%s loses concentration on %s.", "%s kehilangan konsentrasi pada %s.", s.Hero.Name, rules.Spells[s.Conc].Name)
		g.endConc(s)
	}
	return amount
}

func (s *Seat) heal(amount int) int {
	if s.Dead {
		return 0
	}
	before := s.HP
	s.HP = max(before, min(s.maxHP(), before+max(0, amount)))
	s.Saves = [2]int{}
	return s.HP - before
}

func (g *Game) die(s *Seat) {
	s.Dead = true
	g.event("bad", "%s is out of this adventure. The hero survives in your roster.", "%s keluar dari petualangan ini. Pahlawan ini tetap ada di daftarmu.", s.Hero.Name)
}

func (g *Game) endConc(s *Seat) {
	if s.Conc == "" {
		return
	}
	s.Conc = ""
	mine := func(e Effect) bool { return e.Src == s.ID && e.Conc }
	for _, x := range g.Seats {
		x.Effects = slices.DeleteFunc(x.Effects, mine)
	}
	if g.Combat != nil {
		for _, f := range g.Combat.Foes {
			f.Effects = slices.DeleteFunc(f.Effects, mine)
		}
	}
}

func (g *Game) hurtFoe(f *Foe, amount int, kind string) int {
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
	if amount > 0 {
		f.Effects.drop("asleep")
	}
	if f.HP <= 0 && m.Fortitude && amount > 0 && kind != "radiant" && f.save("con", 5+amount) {
		f.HP = 1
		g.event("", "%s should be down, but keeps coming.", "%s seharusnya sudah tumbang, tapi terus maju.", f.Name)
	}
	if f.HP <= 0 {
		f.HP, f.Effects = 0, nil
		g.event("good", "%s is defeated.", "%s dikalahkan.", f.Name)
	}
	return amount
}

/* ---------- fights ---------- */

func (g *Game) startFight(groups []Group) error {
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
			f := &Foe{ID: fmt.Sprintf("f%d-%d", g.Seq, len(c.Foes)), Type: group.Monster, Name: label, HP: hp, Max: hp, Breath: m.Breath != nil}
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
		c.Order = append(c.Order, Order{s.ID, true, d(20) + s.Sheet().Init})
	}
	foeInit := map[string]int{}
	for _, f := range c.Foes {
		if _, ok := foeInit[f.Type]; !ok {
			foeInit[f.Type] = d(20) + mod(f.monster().Abilities[1])
		}
		c.Order = append(c.Order, Order{f.ID, false, foeInit[f.Type]})
	}
	// Heroes were added first, so a stable sort lets them win ties.
	slices.SortStableFunc(c.Order, func(a, b Order) int { return b.Init - a.Init })
	g.Combat = c
	g.event("fight", "Roll for initiative! Against you: %s.", "Pertarungan dimulai! Lawan kalian: %s.", strings.Join(names, ", "))
	g.advance()
	return nil
}

// advance plays foes and unconscious heroes until a hero can act or the fight ends.
func (g *Game) advance() {
	for range 400 {
		if g.over() {
			return
		}
		c := g.Combat
		c.At++
		if c.At >= len(c.Order) {
			c.At = 0
			c.Round++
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
		if s.HP <= 0 {
			g.deathSave(s)
			if s.HP <= 0 {
				continue
			}
		}
		s.Effects.drop("dodge", "reckless")
		if s.Effects.has("heroism") {
			s.Temp = max(s.Temp, s.Sheet().Mods["cha"], 1)
		}
		if s.Effects.has(helpless...) {
			g.event("", "%s cannot act this turn.", "%s tidak bisa bertindak giliran ini.", s.Hero.Name)
			s.Effects.drop(helpless...)
			continue
		}
		c.Turn = &Turn{ID: s.ID, Action: 1, Bonus: 1}
		return
	}
}

func (g *Game) endTurn() {
	if g.Combat != nil {
		g.Combat.Turn = nil
		g.advance()
	}
}

func (g *Game) deathSave(s *Seat) {
	r := d(20)
	if r == 20 {
		s.HP, s.Saves = 1, [2]int{}
		g.event("good", "%s rolls a natural 20 and gets back up with 1 HP!", "%s mendapat angka 20 dan bangkit lagi dengan 1 HP!", s.Hero.Name)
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
	g.event("", "%s makes a death save: %d (%d good, %d bad).", "%s berjuang antara hidup dan mati: %d (%d berhasil, %d gagal).", s.Hero.Name, r, min(3, s.Saves[0]), min(3, s.Saves[1]))
	if s.Saves[1] >= 3 {
		g.die(s)
	} else if s.Saves[0] >= 3 {
		s.HP, s.Saves = 1, [2]int{}
		g.event("good", "%s steadies and comes round with 1 HP.", "%s membaik dan sadar kembali dengan 1 HP.", s.Hero.Name)
	}
}

// over ends the fight when one side is down.
func (g *Game) over() bool {
	c := g.Combat
	if len(c.living()) == 0 {
		xp := 0
		for _, f := range c.Foes {
			if !f.Fled {
				xp += f.monster().XP
			}
		}
		xp /= len(g.Seats)
		g.Cleared = union(g.Cleared, []string{g.Place})
		g.endFight()
		g.event("good", "The fight is won. Everyone gains %d XP.", "Pertarungan dimenangkan. Semua mendapat %d XP.", xp)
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
func (g *Game) setback() {
	lost := 0
	for _, s := range g.Seats {
		lost += s.Hero.Gold / 2
		s.Hero.Gold -= s.Hero.Gold / 2
		s.restore()
	}
	g.Place = g.Adventure.Places[0].ID
	g.event("bad", "The whole party is down. They wake the next day, patched up, back at %s, %d gold poorer. The danger is still out there.", "Seluruh rombongan tumbang. Esok harinya mereka siuman dan sudah dirawat di %s, tapi kehilangan %d emas. Bahayanya masih ada di luar sana.", g.here().Name, lost)
}

func (g *Game) endFight() {
	g.Combat = nil
	for _, s := range g.Seats {
		s.Effects.drop("rage", "dodge", "reckless", "bless", "faith", "heroism", "hidden", "sorcery")
		s.Conc, s.Temp = "", 0
	}
}

func (g *Game) giveXP(xp int) {
	for _, s := range g.Seats {
		before := s.Sheet().HPMax
		for _, up := range s.Hero.gainXP(xp) {
			g.event("good", "%s reaches level %d! Gained: %s.", "%s naik ke level %d! Mendapat: %s.", s.Hero.Name, up.level, cmp.Or(strings.Join(up.got, ", "), "HP"))
			sh := s.Sheet()
			s.HP += sh.HPMax - before
			before = sh.HPMax
			s.Slots, s.Uses = slices.Clone(sh.Slots), freshUses(s.Hero, sh)
		}
	}
}

/* ---------- monsters ---------- */

func (g *Game) foeTurn(f *Foe) {
	m, solo := f.monster(), len(g.Seats) == 1
	if f.Effects.has(helpless...) {
		g.event("", "%s cannot act.", "%s tidak bisa bertindak.", f.Name)
		f.Effects = slices.DeleteFunc(f.Effects, func(e Effect) bool {
			return slices.Contains(helpless, e.ID) && (e.Once || f.save("wis", cmp.Or(e.DC, 10)))
		})
		return
	}
	if m.Breath != nil {
		if f.Breath || d(6) >= 5 {
			f.Breath = false
			dmg := roll(m.Breath.Dmg, false)
			if solo {
				dmg = (dmg + 1) / 2
			}
			g.event("fight", "%s uses %s!", "%s memakai %s!", f.Name, m.Breath.Name)
			targets := g.standing()
			for _, s := range targets[:min(3, len(targets))] {
				n := dmg
				if g.heroSave(s, m.Breath.Save, m.Breath.DC, m.Breath.Name, false) {
					n /= 2
				}
				n = g.hurtHero(s, n, m.Breath.Type, f.Name)
				g.event("", "%s takes %d damage.", "%s menerima %d kerusakan.", s.Hero.Name, n)
			}
			return
		}
	}
	count := m.Count
	if solo {
		count = 1
	}
	for range count {
		up := g.standing()
		if len(up) == 0 {
			return
		}
		s, a := up[rand.IntN(len(up))], m.Attack
		ac := s.Sheet().AC
		r := d20(a.Hit, s.Effects.has("reckless", "restrained") || s.Effects.has(helpless...), s.Effects.has("dodge") || f.Effects.has("restrained", "poisoned", "prone", "sapped"), false)
		f.Effects.drop("sapped")
		crit := r.Pick == 20
		if !crit && (r.Pick == 1 || r.Total < ac) {
			g.event("", "%s attacks %s and misses (%d against AC %d).", "%s menyerang %s tapi meleset (%d melawan AC %d).", f.Name, s.Hero.Name, r.Total, ac)
			continue
		}
		n := g.hurtHero(s, roll(a.Dmg, crit), a.Type, f.Name)
		if a.Plus != "" {
			n += g.hurtHero(s, roll(a.Plus, crit), a.PlusType, f.Name)
		}
		if crit {
			g.event("bad", "%s lands a critical hit on %s for %d damage.", "Serangan telak! %s mengenai %s, %d kerusakan.", f.Name, s.Hero.Name, n)
		} else {
			g.event("bad", "%s hits %s for %d damage (%d against AC %d).", "%s mengenai %s, %d kerusakan (%d melawan AC %d).", f.Name, s.Hero.Name, n, r.Total, ac)
		}
	}
	f.Effects.drop("prone", "poisoned")
	if i := slices.IndexFunc(f.Effects, func(e Effect) bool { return e.ID == "restrained" }); i >= 0 && f.save("str", cmp.Or(f.Effects[i].DC, 10)) {
		f.Effects.drop("restrained")
	}
}

/* ---------- hero turns ---------- */

// Action is a button press or a sentence from a player.
type Action struct {
	Type   string `json:"type"`
	Target string `json:"target"`
	Weapon string `json:"weapon"`
	Smite  bool   `json:"smite"`
	Spell  string `json:"spell"`
	ID     string `json:"id"` // ability
	Text   string `json:"text"`
	Place  string `json:"place"`
	Kind   string `json:"kind"` // of rest
	Manual bool   `json:"manual"`
}

// foe finds the target, or the first foe still standing.
func (g *Game) foe(id string) (*Foe, error) {
	if g.Combat != nil {
		if up := g.Combat.living(); len(up) > 0 {
			return up[max(0, slices.IndexFunc(up, func(f *Foe) bool { return f.ID == id }))], nil
		}
	}
	return nil, bad("There is no foe to target.")
}

// ally finds a friend to help, or the hero themselves.
func (g *Game) ally(id string, self *Seat) *Seat {
	if s, err := g.Seat(id); err == nil && !s.Dead {
		return s
	}
	return self
}

func (g *Game) strike(s *Seat, f *Foe, a Attack) bool {
	sh, t, m := s.Sheet(), g.Combat.Turn, f.monster()
	frozen := f.Effects.has(helpless...)
	r := g.roll(s, Waiting{Label: a.Name, Why: g.tr("against %s", "melawan %s", f.Name), Bonus: a.Hit + s.blessing()},
		frozen || f.Effects.has("outlined", "restrained", "exposed", "vexed") || (f.Effects.has("prone") && !a.Ranged) || s.Effects.has("hidden") || (s.Effects.has("reckless") && a.Ability == "str") || (a.spell && s.Effects.has("sorcery")),
		s.Effects.has("poisoned", "restrained") || (f.Effects.has("prone") && a.Ranged))
	f.Effects.drop("exposed", "vexed")
	s.Effects.drop("hidden")
	r.Attack, r.DC = true, m.AC
	r.OK = r.Pick == 20 || (r.Pick != 1 && r.Total >= m.AC)
	r.Crit = r.OK && (r.Pick == 20 || (frozen && !a.Ranged))
	// The card goes in before "is defeated"; its text follows once the damage is known.
	card := g.log(Entry{T: "roll", Fresh: true, Who: s.Hero.Name, Roll: r})
	if !r.OK {
		card.Text = fmt.Sprintf("%s attacks %s with %s: %d, a miss.", s.Hero.Name, f.Name, a.Name, r.Total)
		if a.Mastery == "graze" && a.Bonus > 0 {
			n := g.hurtFoe(f, a.Bonus, a.Type)
			g.event("", "The blow still grazes %s for %d damage.", "Serangan itu tetap menggores %s, %d kerusakan.", f.Name, n)
		}
		return false
	}

	dmg := roll(a.Dmg, r.Crit)
	var notes []string
	extra := func(dice, what string) {
		n := roll(dice, r.Crit)
		dmg += n
		notes = append(notes, fmt.Sprintf("%d %s", n, what))
	}
	if !a.spell && sh.Savage && !t.Savage {
		t.Savage = true
		dmg = max(dmg, roll(a.Dmg, r.Crit))
	}
	dmg += a.Bonus
	if s.Effects.has("rage") && a.Ability == "str" {
		dmg += 2
	}
	if !a.spell && s.Hero.Cls == "rogue" && !t.Sneak && (a.Finesse || a.Ranged) && (r.Adv > 0 || (r.Adv == 0 && len(g.standing()) > 1)) {
		t.Sneak = true
		extra(fmt.Sprintf("%dd6", (s.Hero.Level+1)/2), "sneak attack")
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
		extra("1d6", "from the mark")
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

	if f.alive() {
		switch a.Mastery {
		case "vex":
			f.Effects.add(Effect{ID: "vexed"})
		case "sap":
			f.Effects.add(Effect{ID: "sapped"})
		case "topple":
			if !f.save("con", 8+sh.Prof+a.Bonus) {
				f.Effects.add(Effect{ID: "prone"})
				g.event("", "%s is knocked prone.", "%s jatuh terjengkang.", f.Name)
			}
		}
		if a.rider != "" {
			f.Effects.add(Effect{ID: a.rider})
		}
	}
	if a.drain {
		s.heal(r.Dmg / 2)
	}
	return true
}

func (s *Seat) canCast(id string) bool {
	level := rules.Spells[id].Level
	return level == 0 || s.Free[id] > 0 || s.slotFor(level) > 0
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
	if sp.Level == 0 {
		return 0, nil
	}
	if s.Free[id] > 0 {
		s.Free[id]--
		return sp.Level, nil
	}
	l := s.slotFor(sp.Level)
	if l == 0 {
		return 0, bad("No spell slots left for %s.", sp.Name)
	}
	s.Slots[l-1]--
	return l, nil
}

// spendSpell is for spells whose effect the narrator decides.
func (g *Game) spendSpell(s *Seat, id string) error {
	if !s.Sheet().knows(id) {
		return bad("Your hero does not know that spell.")
	}
	if _, err := s.paySlot(id); err != nil {
		return err
	}
	g.event("", "%s casts %s.", "%s merapal %s.", s.Hero.Name, rules.Spells[id].Name)
	return nil
}

var conditionsID = map[string]string{"stunned": "tertegun", "restrained": "terjerat", "outlined": "berpendar", "asleep": "tertidur", "paralyzed": "lumpuh", "prone": "jatuh", "exposed": "terbuka"}

// cast reports whether the narrator should work out the effect.
func (g *Game) cast(s *Seat, act Action) (story bool, err error) {
	sh, id, sp, name := s.Sheet(), act.Spell, rules.Spells[act.Spell], s.Hero.Name
	if sp.Kind == "story" || (g.Combat == nil && sp.Kind != "heal" && sp.Kind != "ward") {
		if !g.isTurn(s) {
			return false, bad("Wait for your turn.")
		}
		return true, g.spendSpell(s, id)
	}
	if !sh.knows(id) {
		return false, bad("Your hero does not know that spell.")
	}
	var t *Turn
	if g.Combat != nil {
		t = g.Combat.Turn
		if sp.Bonus && t.Bonus == 0 {
			return false, bad("You have used your bonus action.")
		}
		if !sp.Bonus && t.Action == 0 {
			return false, bad("You have used your action.")
		}
		if sp.Level > 0 && t.Cast && s.Free[id] == 0 {
			return false, bad("Only one spell slot per turn.")
		}
	}
	var target *Foe
	if sp.Kind != "heal" && sp.Kind != "ward" {
		if target, err = g.foe(act.Target); err != nil {
			return false, err
		}
	}
	level, err := s.paySlot(id)
	if err != nil {
		return false, err
	}
	up := level - sp.Level
	if t != nil {
		if sp.Bonus {
			t.Bonus = 0
		} else {
			t.Action, t.Attacks = 0, 0
		}
		t.Cast = t.Cast || sp.Level > 0
	}
	if sp.Conc {
		g.endConc(s)
		s.Conc = id
	}
	dc := sh.SpellDC
	if s.Effects.has("sorcery") {
		dc++
	}
	dice := sp.Dmg
	if sp.Level == 0 && s.Hero.Level >= 5 && !sp.Beams {
		dice += "+" + sp.Dmg
	}
	if sp.Up != "" {
		dice += strings.Repeat("+"+sp.Up, up)
	}
	friends := func(n int) (who []*Seat) {
		if !sp.Party {
			return []*Seat{g.ally(act.Target, s)}
		}
		for _, x := range g.Seats {
			if !x.Dead && len(who) < n {
				who = append(who, x)
			}
		}
		return who
	}

	switch sp.Kind {
	case "attack":
		a := Attack{Name: sp.Name, Hit: sh.SpellHit, Dmg: dice, Type: sp.Type, Ranged: true, spell: true, rider: sp.Rider, drain: sp.Drain}
		if sp.AddMod {
			a.Bonus = sh.SpellMod
		}
		beams := 1
		if sp.Beams && s.Hero.Level >= 5 {
			beams = 2
		}
		for range beams {
			if f, err := g.foe(target.ID); err == nil {
				g.strike(s, f, a)
			}
		}
	case "save":
		g.event("", "%s casts %s (DC %d).", "%s merapal %s (DC %d).", name, sp.Name, dc)
		dmg := roll(dice, false)
		for _, f := range g.Combat.group(target, max(1, sp.Targets)) {
			n, saved := dmg, f.save(sp.Save, dc)
			if saved {
				n = 0
				if sp.Half {
					n = dmg / 2
				}
			}
			switch {
			case !saved:
				g.event("", "%s fails the save and takes %d damage.", "%s gagal bertahan dan menerima %d kerusakan.", f.Name, n)
			case n > 0:
				g.event("", "%s resists but still takes %d damage.", "%s bertahan tapi tetap menerima %d kerusakan.", f.Name, n)
			default:
				g.event("", "%s resists.", "%s berhasil bertahan.", f.Name)
			}
			if !saved && sp.Rider != "" {
				f.Effects.add(Effect{ID: sp.Rider})
			}
			if n > 0 {
				g.hurtFoe(f, n, sp.Type)
			}
		}
	case "missile":
		n := 3 + up
		dmg := roll(fmt.Sprintf("%dd4+%d", n, n), false)
		g.event("", "%s’s %d magic missiles slam into %s for %d damage.", "%[2]d panah sihir %[1]s menghantam %[3]s, %[4]d kerusakan.", name, n, target.Name, dmg)
		g.hurtFoe(target, dmg, sp.Type)
	case "heal":
		for _, x := range friends(len(g.Seats)) {
			g.event("good", "%s casts %s. %s regains %d HP.", "%s merapal %s. HP %s pulih %d.", name, sp.Name, x.Hero.Name, x.heal(roll(dice, false)+sh.SpellMod))
		}
	case "ward":
		who := friends(3 + up)
		if sp.Self {
			who = []*Seat{s}
		}
		var names []string
		for _, x := range who {
			if sp.Effect == "aid" && !x.Effects.has("aid") {
				x.HP += 5
			}
			x.Effects.drop(sp.Effect)
			x.Effects.add(Effect{ID: sp.Effect, Src: s.ID, Conc: sp.Conc})
			names = append(names, x.Hero.Name)
		}
		g.event("good", "%s casts %s on %s.", "%s merapal %s pada %s.", name, sp.Name, strings.Join(names, ", "))
	case "control":
		g.event("", "%s casts %s (DC %d).", "%s merapal %s (DC %d).", name, sp.Name, dc)
		n := sp.Max
		if sp.Humanoid {
			n += up
		}
		for _, f := range g.Combat.group(target, n) {
			switch {
			case sp.Humanoid && !f.monster().Humanoid:
				g.event("", "%s is not humanoid, so nothing happens.", "%s bukan manusia atau sejenisnya, jadi tidak terjadi apa-apa.", f.Name)
			case f.save(sp.Save, dc):
				g.event("", "%s resists.", "%s berhasil bertahan.", f.Name)
			default:
				g.condition(f, Effect{ID: sp.Effect, Src: s.ID, Conc: sp.Conc, Once: sp.Once, DC: dc})
			}
		}
	case "mark":
		target.Effects.add(Effect{ID: "marked", Src: s.ID, Conc: true})
		g.event("", "%s marks %s with %s.", "%s menandai %s dengan %s.", name, target.Name, sp.Name)
	}
	return false, nil
}

func (g *Game) condition(f *Foe, e Effect) {
	f.Effects.add(e)
	g.event("", "%[1]s is %[2]s.", "%[1]s %[3]s.", f.Name, e.ID, conditionsID[e.ID])
}

// Ability is a class or species power the player can press.
type Ability struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Cost string `json:"cost"` // action, bonus or free
	Left int    `json:"left"`
	Note string `json:"note"`
}

func (g *Game) abilities(s *Seat) (out []Ability) {
	h, fight := s.Hero, g.Combat != nil
	add := func(id, name, cost string, left int, note string, a ...any) {
		out = append(out, Ability{id, name, cost, left, fmt.Sprintf(note, a...)})
	}
	// has adds a power that the hero owns a number of uses of.
	has := func(when bool, id, name, cost, note string, a ...any) {
		if left, ok := s.Uses[id]; ok && when {
			add(id, name, cost, left, note, a...)
		}
	}
	has(fight && !s.Effects.has("rage"), "rage", "Rage", "bonus", "Resist weapon damage and hit harder")
	if h.Cls == "barbarian" && h.Level >= 2 && fight && !s.Effects.has("reckless") {
		add("reckless", "Reckless attack", "free", 1, "Advantage on Strength attacks, but foes get it on you")
	}
	has(true, "secondwind", "Second Wind", "bonus", "Heal 1d10+%d", h.Level)
	has(fight, "surge", "Action Surge", "free", "Take another action")
	has(len(g.Seats) > 1, "inspire", "Bardic Inspiration", "bonus", "Give a friend a d6")
	has(true, "layonhands", "Lay on Hands", "bonus", "%d HP in the pool", s.Uses["layonhands"])
	has(fight && !s.Effects.has("sorcery"), "sorcery", "Innate Sorcery", "bonus", "Advantage on spell attacks")
	if h.Cls == "monk" && fight {
		add("fist", "Extra strike", "bonus", 1, "One unarmed strike")
	}
	has(fight, "focus", "Flurry of Blows", "bonus", "Two unarmed strikes")
	has(true, "spark", "Divine Spark", "action", "Heal a friend for 1d8 + Wisdom")
	if h.Cls == "rogue" && fight && !s.Effects.has("hidden") {
		cost := "action"
		if h.Level >= 2 {
			cost = "bonus"
		}
		add("hide", "Hide", cost, 1, "Stealth DC 15 for advantage on your next attack")
	}
	has(fight, "breath", "Breath weapon", "action", "%dd10 to up to three foes", breathDice(h))
	has(fight, "rush", "Adrenaline Rush", "bonus", "Gain temporary hit points")
	return out
}

func breathDice(h *Hero) int {
	if h.Level >= 5 {
		return 2
	}
	return 1
}

func (g *Game) useAbility(s *Seat, act Action) error {
	list := g.abilities(s)
	i := slices.IndexFunc(list, func(a Ability) bool { return a.ID == act.ID })
	if i < 0 {
		return bad("You cannot use that now.")
	}
	a, h, sh, n := list[i], s.Hero, s.Sheet(), s.Hero.Name
	if a.Left <= 0 {
		return bad("%s is used up. Rest to get it back.", a.Name)
	}
	friend, cost := g.ally(act.Target, s), 1
	switch a.ID {
	case "inspire":
		if friend == s {
			return bad("Choose a friend to inspire.")
		}
	case "layonhands":
		if cost = min(friend.maxHP()-friend.HP, a.Left); cost <= 0 {
			return bad("They are already at full health.")
		}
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
	if _, ok := s.Uses[a.ID]; ok {
		s.Uses[a.ID] -= cost
	}
	switch a.ID {
	case "rage":
		s.Effects.add(Effect{ID: "rage"})
		g.event("", "%s flies into a rage!", "%s mengamuk!", n)
	case "reckless":
		s.Effects.add(Effect{ID: "reckless"})
		g.event("", "%s throws caution away.", "%s menyerang tanpa pikir panjang.", n)
	case "secondwind":
		g.event("good", "%s catches a second wind and regains %d HP.", "%s mengumpulkan tenaga lagi dan memulihkan %d HP.", n, s.heal(d(10)+h.Level))
	case "surge":
		g.Combat.Turn.Action, g.Combat.Turn.Attacks = 1, 0
		g.event("", "%s surges into another action!", "%s memaksa diri untuk bertindak sekali lagi!", n)
	case "inspire":
		friend.Inspired = true
		g.event("good", "%s inspires %s with a d6.", "%s menyemangati %s dengan d6.", n, friend.Hero.Name)
	case "layonhands":
		g.event("good", "%s lays on hands. %s regains %d HP.", "%s menyembuhkan dengan sentuhan. HP %s pulih %d.", n, friend.Hero.Name, friend.heal(cost))
	case "sorcery":
		s.Effects.add(Effect{ID: "sorcery"})
		g.event("", "Magic crackles around %s.", "Sihir berkobar di sekeliling %s.", n)
	case "fist", "focus":
		blows := map[string]int{"fist": 1, "focus": 2}[a.ID]
		for range blows {
			if f, err := g.foe(act.Target); err == nil {
				g.strike(s, f, sh.Attacks[0]) // a monk's first weapon is the unarmed strike
			}
		}
	case "spark":
		g.event("good", "%s channels a divine spark. %s regains %d HP.", "%s menyalurkan percikan suci. HP %s pulih %d.", n, friend.Hero.Name, friend.heal(d(8)+sh.Mods["wis"]))
	case "hide":
		if ok, _ := g.check(s, "stealth", 15, g.tr("to hide", "untuk bersembunyi"), ""); ok {
			s.Effects.add(Effect{ID: "hidden"})
		}
	case "breath":
		target, err := g.foe(act.Target)
		if err != nil {
			return err
		}
		g.event("fight", "%s breathes %s!", "%[1]s menyemburkan napas naga!", n, sh.Breath)
		dmg := roll(fmt.Sprintf("%dd10", breathDice(h)), false)
		for _, f := range g.Combat.group(target, 3) {
			v := dmg
			if f.save("dex", 8+sh.Mods["con"]+sh.Prof) {
				v /= 2
			}
			g.event("", "%s takes %d damage.", "%s menerima %d kerusakan.", f.Name, v)
			g.hurtFoe(f, v, sh.Breath)
		}
	case "rush":
		s.Temp = max(s.Temp, sh.Prof)
		g.event("", "%s rushes with adrenaline and gains %d temporary HP.", "Adrenalin %s terpacu dan memberi %d HP sementara.", n, sh.Prof)
	}
	return nil
}

func (g *Game) drinkPotion(s *Seat, target string) error {
	if s.Hero.Potions <= 0 {
		return bad("No healing potions left.")
	}
	if g.Combat != nil {
		if g.Combat.Turn.Bonus == 0 {
			return bad("You have used your bonus action.")
		}
		g.Combat.Turn.Bonus = 0
	}
	s.Hero.Potions--
	x := g.ally(target, s)
	n := x.heal(roll("2d4+2", false))
	if x == s {
		g.event("good", "%s drinks a healing potion and regains %d HP.", "%s meminum ramuan penyembuh dan memulihkan %d HP.", s.Hero.Name, n)
	} else {
		g.event("good", "%s gives %s a healing potion. They regain %d HP.", "%s memberi %s ramuan penyembuh dan memulihkan %d HP.", s.Hero.Name, x.Hero.Name, n)
	}
	return nil
}

// heroAct plays a button press. ended means the turn passed and there is
// something to narrate; story means the narrator decides what a spell does.
func (g *Game) heroAct(s *Seat, act Action) (ended, story bool, err error) {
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
	case "cast":
		story, err = g.cast(s, act)
	case "attack", "dodge", "end":
		if c == nil {
			return false, false, bad("There is no fight right now.")
		}
		switch act.Type {
		case "attack":
			err = g.attack(s, act)
		case "dodge":
			if c.Turn.Action == 0 {
				return false, false, bad("You have used your action.")
			}
			c.Turn.Action = 0
			s.Effects.add(Effect{ID: "dodge"})
			g.event("", "%s focuses on defence.", "%s fokus bertahan.", s.Hero.Name)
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
	if !g.moreToDo(s) {
		g.endTurn()
		return true, false, nil
	}
	return false, false, nil
}

func (g *Game) attack(s *Seat, act Action) error {
	t, sh := g.Combat.Turn, s.Sheet()
	a := sh.Attacks[max(0, slices.IndexFunc(sh.Attacks, func(a Attack) bool { return a.ID == act.Weapon }))]
	f, err := g.foe(act.Target)
	if err != nil {
		return err
	}
	if t.Action == 0 && t.Attacks == 0 {
		return bad("You have used your action.")
	}
	if act.Smite {
		if s.Hero.Cls != "paladin" || s.Hero.Level < 2 {
			return bad("Divine Smite comes at paladin level 2.")
		}
		if t.Bonus == 0 {
			return bad("You have used your bonus action.")
		}
		if a.smite = s.slotFor(1); a.smite == 0 {
			return bad("No spell slots left to smite.")
		}
	}
	if t.Attacks == 0 {
		t.Action, t.Attacks = 0, sh.AttacksPerTurn
	}
	t.Attacks--
	if g.strike(s, f, a) && a.smite > 0 {
		s.Slots[a.smite-1]--
		t.Bonus = 0
	}
	return nil
}

// moreToDo reports whether the hero still has something useful to press this turn.
func (g *Game) moreToDo(s *Seat) bool {
	t, sh := g.Combat.Turn, s.Sheet()
	if t.Action > 0 || t.Attacks > 0 {
		return true
	}
	for _, a := range g.abilities(s) {
		if a.Left > 0 && (a.ID == "surge" || (t.Bonus > 0 && a.Cost == "bonus" && a.ID != "secondwind")) {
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
		return sp.Bonus && s.canCast(id) && (sp.Kind != "heal" || hurt) && !(sp.Conc && s.Conc == id)
	})
}

/* ---------- between fights ---------- */

func (g *Game) rest(long bool) error {
	if g.Combat != nil {
		return bad("No resting in the middle of a fight.")
	}
	if long {
		if g.Rests.Long >= 2 {
			return bad("There is no time for another long rest in this adventure.")
		}
		g.Rests.Long++
		g.Rests.Short = 0
		for _, s := range g.Seats {
			if !s.Dead {
				s.restore()
				s.Inspiration = s.Inspiration || rules.Species[s.Hero.Species].Inspiration
			}
		}
		g.event("good", "The party takes a long rest. Everything is restored.", "Rombongan beristirahat semalaman. Semuanya pulih.")
		return nil
	}
	if g.Rests.Short >= 3 {
		return bad("The party has rested enough. Press on, or take a long rest.")
	}
	g.Rests.Short++
	for _, s := range g.Seats {
		if s.Dead {
			continue
		}
		sh, c, n := s.Sheet(), rules.Classes[s.Hero.Cls], (s.Hero.Level+1)/2
		s.heal(roll(fmt.Sprintf("%dd%d", n, c.HD), false) + sh.Mods["con"]*n)
		full := freshUses(s.Hero, sh)
		for _, k := range []string{"rage", "secondwind", "spark"} {
			if full[k] > 0 {
				s.Uses[k] = min(full[k], s.Uses[k]+1)
			}
		}
		for _, k := range []string{"surge", "focus"} {
			if full[k] > 0 {
				s.Uses[k] = full[k]
			}
		}
		if c.Pact {
			s.Slots = slices.Clone(sh.Slots)
		}
		if s.Uses["recovery"] > 0 {
			s.Uses["recovery"] = 0
			for l := min(n, len(s.Slots)); l >= 1; l-- {
				for n >= l && s.Slots[l-1] < sh.Slots[l-1] {
					s.Slots[l-1]++
					n -= l
				}
			}
		}
	}
	g.event("good", "The party takes a short rest and patches up.", "Rombongan beristirahat sebentar dan merawat luka.")
	return nil
}

func (g *Game) reachable() []string {
	if g.Combat != nil {
		return nil
	}
	return g.here().Links
}

// travel moves the party and reports whether the place is new to them.
func (g *Game) travel(id string) (first bool, err error) {
	if g.Combat != nil {
		return false, bad("You cannot leave in the middle of a fight.")
	}
	if !slices.Contains(g.reachable(), id) {
		return false, bad("You cannot get there directly from here. Reachable: %s", strings.Join(g.reachable(), ", "))
	}
	first = !slices.Contains(g.Seen, id)
	g.Place, g.Seen = id, union(g.Seen, []string{id})
	g.event("move", "The party travels to %s.", "Rombongan pergi ke %s.", g.here().Name)
	return first, nil
}

// prepared is the encounter written for this place, scaled to the party.
func (g *Game) prepared() (foes []Group) {
	p, top := g.here(), 0
	if slices.Contains(g.Cleared, p.ID) {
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
func (g *Game) claim() bool {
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
		g.Seats[0].Hero.Items = append(g.Seats[0].Hero.Items, p.Loot.Item)
	}
	g.event("good", "Found: %s.", "Ditemukan: %s.", p.Loot.list(g))
	return true
}

func (g *Game) treasure() bool {
	p := g.here()
	return p.Loot != Loot{} && !slices.Contains(g.Done, "loot:"+p.ID)
}

func (g *Game) finish(victory bool, epilogue string) {
	if g.Status != "playing" {
		return
	}
	if g.Combat != nil {
		g.endFight()
	}
	g.Epilogue = cut(epilogue, 400)
	if !victory {
		g.Status = "lost"
		g.event("bad", "The adventure ends here. Your heroes live to try another.", "Petualangan berakhir di sini. Pahlawan kalian selamat untuk mencoba yang lain.")
		return
	}
	g.Status = "won"
	r := g.Adventure.Reward
	for _, s := range g.Seats {
		s.Hero.Gold += r.Gold
		s.Hero.Victories++
	}
	g.event("good", "Adventure complete! Everyone earns %d XP and %d gold.", "Petualangan selesai! Semua mendapat %d XP dan %d emas.", r.XP, r.Gold)
	g.giveXP(r.XP)
}

// Leave takes a player out of the party. The caller keeps the last one from leaving.
func (g *Game) Leave(s *Seat) {
	acting := g.isTurn(s)
	if acting {
		g.pass()
	}
	g.endConc(s)
	g.Seats = slices.DeleteFunc(g.Seats, func(x *Seat) bool { return x == s })
	g.event("", "%s leaves the party.", "%s meninggalkan rombongan.", s.Hero.Name)
	if c := g.Combat; c != nil {
		i := slices.IndexFunc(c.Order, func(o Order) bool { return o.ID == s.ID })
		if i >= 0 {
			c.Order = slices.Delete(c.Order, i, i+1)
			if i <= c.At {
				c.At--
			}
		}
		if acting {
			g.endTurn()
		}
	}
}

func (g *Game) PlaceName() string { return g.here().Name }
