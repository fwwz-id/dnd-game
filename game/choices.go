package game

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
)

// The decisions that a class leaves to the player, such as a fighting style or
// which spells to prepare. A hero always has a full set of good picks, so nobody
// must decide before they can play; players change them when the rules allow it.

// Choice is one decision of a class.
type Choice struct {
	ID   string      `json:"id"`
	Name string      `json:"name"`
	Pick map[int]int `json:"pick"` // how many, from which level on
	When string      `json:"when"` // to change it later: after a long rest, on a new level, or never when empty
	From []string    `json:"from"` // best first
}

// Option is something to pick that is not a skill, a spell or an animal.
type Option struct {
	Name    string           `json:"name"`
	Text    string           `json:"text"`
	Level   int              `json:"level"`
	Cost    int              `json:"cost"` // in sorcery points
	Martial string           `json:"martial"`
	Wears   []string         `json:"wears"`
	More    int              `json:"more"`   // cantrips
	Wise    []string         `json:"wise"`   // skills that Wisdom adds to
	Always  map[int][]string `json:"always"` // spells that come on top of the prepared ones
	AtWill  []string         `json:"atWill"` // spells that need no slot
	Resist  map[int]string   `json:"resist"` // a kind of damage, by level
	Needs   string           `json:"needs"`  // another option
}

// Decision is a choice as its player sees it now.
type Decision struct {
	Choice
	N    int      `json:"n"`
	Got  []string `json:"got"`
	Open bool     `json:"open"` // can be changed now
	New  bool     `json:"new"`  // the player has not looked at it yet
}

// upTo is the entry for the highest level that a hero has reached.
func upTo[T any](levels map[int]T, level int) (n T) {
	for l := range level + 1 {
		if v, ok := levels[l]; ok {
			n = v
		}
	}
	return n
}

func spellsBy(levels map[int][]string, level int) (ids []string) {
	for l := range level + 1 {
		ids = append(ids, levels[l]...)
	}
	return ids
}

// feat is the talent that every hero picks at level 4.
var feat = Choice{ID: "feat", Name: "Feat", Pick: map[int]int{4: 1}, From: []string{"scores", "grappler"}}

// The last gift of every class, and the ability that it raises above what mortals can reach.
var (
	boon  = Choice{ID: "boon", Name: "Epic Boon", Pick: map[int]int{19: 1}, From: []string{"offense", "prowess", "fate", "travel", "night", "truesight"}}
	boost = Choice{ID: "boost", Name: "One more ability point", Pick: map[int]int{19: 1}}
)

// gifts are the choices whose spells need no slot once a day.
var gifts = []string{"intervention", "arcanum6", "arcanum7", "arcanum8", "arcanum9", "signature"}

func (h *Hero) grappler() bool { return h.Level >= 4 && h.decide(feat)[0] == "grappler" }

// raises is the levels that bring two more ability points.
func (c Class) raises() []int {
	if c.Raises != nil {
		return c.Raises
	}
	return []int{4, 8, 12, 16}
}

// points is how many ability points a hero has got by now.
func (h *Hero) points() (n int) {
	for _, l := range rules.Classes[h.Cls].raises() {
		if h.Level >= l {
			n += 2
		}
	}
	return n
}

// boosts is what those points add to the scores.
func (h *Hero) boosts() map[string]int {
	b := map[string]int{}
	if h.Level >= 4 {
		for _, id := range h.picks("asi") {
			b[id[:3]]++
		}
	}
	return b
}

func (h *Hero) choices() (list []Choice) {
	c := rules.Classes[h.Cls]
	list = slices.Clone(c.Choices)
	when := "level"
	if slices.Contains([]string{"cleric", "druid", "paladin", "ranger", "wizard"}, h.Cls) {
		when = "rest"
	}
	if n := c.Cantrips; n > 0 {
		n += upTo(map[int]int{4: 1, 10: 2}, h.Level)
		for _, id := range h.picks("order") {
			n += rules.Options[id].More
		}
		list = append(list, Choice{ID: "cantrips", Name: "Cantrips", Pick: map[int]int{1: n}, When: "level"})
	}
	if c.Prepared != nil {
		list = append(list, Choice{ID: "spells", Name: "Prepared spells", Pick: map[int]int{1: c.Prepared[h.Level]}, When: when})
	}
	if h.Level >= 4 {
		n := h.points()
		if h.grappler() {
			n--
		}
		list = append(list, feat, Choice{ID: "asi", Name: "Ability points", Pick: map[int]int{4: n}})
	}
	list = append(list, boon, boost)
	return slices.DeleteFunc(list, func(x Choice) bool { return upTo(x.Pick, h.Level) == 0 })
}

// wilder is the druid level at which stronger animals can be picked, by their XP.
var wilder = map[int]int{100: 4, 200: 8}

// offer is what a hero can pick from, best first.
func (h *Hero) offer(x Choice) []string {
	c := rules.Classes[h.Cls]
	byClass := func(ids []string) []string {
		ids = slices.Clone(ids)
		slices.SortStableFunc(ids, func(a, b string) int {
			return cmp.Compare(slices.Index(c.Prime, rules.Skills[a][1]), slices.Index(c.Prime, rules.Skills[b][1]))
		})
		return ids
	}
	switch x.ID {
	case "skills":
		from := x.From
		if from == nil {
			from = skillKeys
		}
		known := union(rules.Backgrounds[h.Background].Skills, h.Skills)
		return slices.DeleteFunc(byClass(from), func(id string) bool { return slices.Contains(known, id) })
	case "feat":
		return slices.DeleteFunc(slices.Clone(x.From), func(id string) bool {
			return id == "grappler" && max(h.Base["str"]+h.Bonus["str"], h.Base["dex"]+h.Bonus["dex"]) < 13
		})
	case "asi": // each point is a pick of its own, so that two can go to one ability
		var from []string
		for _, k := range c.Prime {
			most := min(h.points(), 20-h.Base[k]-h.Bonus[k])
			if h.points() == 2 && h.grappler() { // the feat itself gives one point
				if most = min(1, most); k != "str" && k != "dex" {
					continue
				}
			}
			if most > 0 {
				from = append(from, k)
			}
			for i := 2; i <= most; i++ {
				from = append(from, fmt.Sprint(k, i))
			}
		}
		return from
	case "boon":
		if c.Cantrips > 0 {
			return append([]string{"recall"}, x.From...)
		} else if c.Cast != "" {
			return append(slices.Clone(x.From), "recall")
		}
		return x.From
	case "boost":
		return slices.DeleteFunc(slices.Clone(c.Prime), func(k string) bool {
			return h.has("offense") && k != "str" && k != "dex" || h.has("recall") && k != "int" && k != "wis" && k != "cha"
		})
	case "arcanum6", "arcanum7", "arcanum8", "arcanum9", "mastery", "mastery2", "signature":
		l := map[string]int{"mastery": 1, "mastery2": 2, "signature": 3}[x.ID]
		if l == 0 {
			l = int(x.ID[7] - '0')
		}
		return slices.DeleteFunc(union(x.From, spellsFor(h.Cls, l)), func(id string) bool {
			sp := rules.Spells[id]
			return sp.Kind == "reaction" || l < 3 && (sp.Bonus || sp.Slow)
		})
	case "discoveries", "intervention":
		lists := []string{"cleric"}
		if x.ID == "discoveries" {
			lists = append(lists, "druid", "wizard")
		}
		var from []string
		for l := len(c.Slots[h.Level]); l >= 0; l-- {
			for _, cls := range lists {
				from = union(from, spellsFor(cls, l))
			}
		}
		if h.is("cleric", 20) {
			from = append(from, "wish")
		}
		return slices.DeleteFunc(union(x.From, from), func(id string) bool {
			sp := rules.Spells[id]
			return slices.Contains(c.Always[1], id) || x.ID == "discoveries" && slices.Contains(sp.Classes, h.Cls) || x.ID == "intervention" && (sp.Level == 0 || sp.Level > 5 && !(id == "wish" && h.Level >= 20) || sp.Kind == "reaction")
		})
	case "expertise":
		return slices.DeleteFunc(byClass(h.trained()), func(id string) bool { return x.From != nil && !slices.Contains(x.From, id) })
	case "cantrips", "spells":
		var from, story, others []string
		for l := range len(c.Slots[h.Level]) + 1 {
			if (l == 0) != (x.ID == "cantrips") {
				continue
			}
			var useful []string
			for _, id := range spellsFor(h.Cls, l) {
				if rules.Spells[id].Kind == "story" {
					story = append(story, id)
				} else {
					useful = append(useful, id)
				}
			}
			from = append(useful, from...)
			if l > 0 && h.is("bard", 10) { // Magical Secrets
				others = slices.Concat(spellsFor("cleric", l), spellsFor("druid", l), spellsFor("wizard", l), others)
			}
		}
		given := h.given()
		from = slices.DeleteFunc(append(from, story...), func(id string) bool { return slices.Contains(given, id) })
		// The spells that came later go last, so that a hero whose player never chose keeps their magic.
		from = slices.Concat(slices.DeleteFunc(slices.Clone(from), func(id string) bool { return later[id] }), slices.DeleteFunc(slices.Clone(from), func(id string) bool { return !later[id] }))
		return union(from, slices.DeleteFunc(others, func(id string) bool { return slices.Contains(given, id) }))
	}
	return slices.DeleteFunc(slices.Clone(x.From), func(id string) bool {
		o := rules.Options[id]
		return max(o.Level, wilder[rules.Monsters[id].XP]) > h.Level || o.Needs != "" && !slices.Contains(h.Picks[x.ID], o.Needs)
	})
}

// chosen is what the player picked for a choice, before the game fills it up.
func (h *Hero) chosen(id string) []string {
	switch id { // these also hold what the game picked on a new level
	case "cantrips":
		return h.Cantrips
	case "spells":
		return h.Spells
	case "asi": // heroes from before there was a choice
		if h.Picks[id] == nil {
			for k, n := range h.ASI {
				return []string{k, k + "2"}[:min(n, 2)]
			}
		}
	}
	return h.Picks[id]
}

func (h *Hero) decide(x Choice) []string {
	n := upTo(x.Pick, h.Level)
	if n == 0 {
		return nil
	}
	from := h.offer(x)
	got := slices.DeleteFunc(slices.Clone(h.chosen(x.ID)), func(id string) bool { return !slices.Contains(from, id) })
	got = union(got, from)
	return got[:min(n, len(got))]
}

// picks is what a hero has for a choice: the player's own picks, and the best of the rest.
func (h *Hero) picks(id string) []string {
	list := rules.Classes[h.Cls].Choices
	if slices.Contains([]string{"cantrips", "spells", "asi", "boon", "boost"}, id) {
		list = h.choices()
	}
	for _, x := range list {
		if x.ID == id {
			return h.decide(x)
		}
	}
	return nil
}

func (h *Hero) trained() []string {
	return union(rules.Backgrounds[h.Background].Skills, h.Skills, h.picks("skills"))
}

// options are the names of everything picked that has rules of its own.
func (h *Hero) options() (ids []string) {
	for _, x := range rules.Classes[h.Cls].Choices {
		if x.From != nil && rules.Options[x.From[0]].Name != "" {
			ids = append(ids, h.decide(x)...)
		}
	}
	return append(ids, h.decide(boon)...)
}

func (h *Hero) has(option string) bool { return slices.Contains(h.options(), option) }

// is reports whether a hero is of a class and has reached a level.
func (h *Hero) is(cls string, level int) bool { return h.Cls == cls && h.Level >= level }

// tier is how many dice a cantrip has.
func (h *Hero) tier() int {
	n := 1
	for _, l := range []int{5, 11, 17} {
		if h.Level >= l {
			n++
		}
	}
	return n
}

// die is the size of a die that grows with the hero.
func (h *Hero) die(from int, levels ...int) int {
	for _, l := range levels {
		if h.Level >= l {
			from += 2
		}
	}
	return from
}

// twists is how many tricks fit on one blow.
func (h *Hero) twists() int {
	if h.is("barbarian", 17) || h.is("rogue", 11) {
		return 2
	}
	return 1
}

// brutality is the dice of a Brutal Strike, and prey those of Hunter’s Mark.
func (h *Hero) brutality() string { return upTo(map[int]string{1: "1d10", 17: "2d10"}, h.Level) }
func (h *Hero) prey() string {
	if h.is("ranger", 20) {
		return "1d10"
	}
	return "1d6"
}

// divine is what holy or wild power adds to a weapon.
func (h *Hero) divine() string {
	if h.is("cleric", 14) || h.is("druid", 15) {
		return "2d8"
	}
	return "1d8"
}

func (h *Hero) martialDie() int { return h.die(6, 5, 11, 17) }

// muse is the die of Bardic Inspiration.
func (h *Hero) muse() int { return h.die(6, 5, 10, 15) }

// anger is what rage adds to the damage.
func (h *Hero) anger() int { return upTo(map[int]int{1: 2, 9: 3, 16: 4}, h.Level) }

// class is the hero's class with the training from their options.
func (h *Hero) class() Class {
	c := rules.Classes[h.Cls]
	for _, id := range h.options() {
		o := rules.Options[id]
		c.Martial, c.Wears = cmp.Or(o.Martial, c.Martial), union(c.Wears, o.Wears)
	}
	return c
}

// given is the spells that a hero always has, on top of the ones they pick.
func (h *Hero) given() []string {
	ids := spellsBy(rules.Classes[h.Cls].Always, h.Level)
	for _, id := range []string{"discoveries", "mastery", "mastery2", "signature"} {
		ids = append(ids, h.picks(id)...)
	}
	for _, id := range h.options() {
		ids = append(append(ids, spellsBy(rules.Options[id].Always, h.Level)...), rules.Options[id].AtWill...)
	}
	return ids
}

func (h *Hero) atWill(spell string) bool {
	return slices.Contains(h.picks("mastery"), spell) || slices.Contains(h.picks("mastery2"), spell) ||
		slices.ContainsFunc(h.options(), func(id string) bool { return slices.Contains(rules.Options[id].AtWill, spell) })
}

// learn keeps the magic that the player or the game picked, so that a later level only adds to it.
func (h *Hero) learn() {
	if got, ok := h.Picks["cantrips"]; ok && len(got) > 0 {
		h.Cantrips = union(got, h.Cantrips)
	}
	if got, ok := h.Picks["spells"]; ok && len(got) > 0 {
		h.Spells = union(got, h.Spells)
	}
	h.Cantrips, h.Spells = h.picks("cantrips"), h.picks("spells")
}

// Decisions is every choice of a hero. rested means that they just slept.
func (h *Hero) Decisions(rested bool) []Decision {
	list := []Decision{}
	for _, x := range h.choices() {
		d := Decision{Choice: x, N: upTo(x.Pick, h.Level), Got: h.decide(x)}
		d.From = h.offer(x)
		d.New = len(h.Picks[x.ID]) < d.N && len(d.From) > d.N
		d.Open = len(d.From) > d.N && (d.New || h.Fresh && x.When != "" || rested && x.When == "rest")
		list = append(list, d)
	}
	return list
}

// Choose changes one of the hero's decisions.
func (h *Hero) Choose(id string, picks []string, rested bool) error {
	list := h.Decisions(rested)
	i := slices.IndexFunc(list, func(d Decision) bool { return d.ID == id })
	switch {
	case i < 0:
		return bad("Unknown action.")
	case !list[i].Open && list[i].When == "rest":
		return bad("You can change this after a long rest, before the next fight.")
	case !list[i].Open:
		return bad("You can change this when you reach a new level.")
	case !allowed(picks, list[i].From, list[i].N):
		return bad("Choose %d.", list[i].N)
	}
	h.Picks = maps.Clone(h.Picks)
	if h.Picks == nil {
		h.Picks = map[string][]string{}
	}
	h.Picks[id] = picks
	h.learn()
	return nil
}
