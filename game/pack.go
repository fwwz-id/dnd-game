package game

import (
	"cmp"
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"
)

// What heroes own: weapons and armor they can use, and things from the story.

// Gear is a weapon or a piece of armor. A hero's first weapon is the one in hand.
type Gear struct {
	ID   string `json:"id"`   // in the rules
	Name string `json:"name"` // the same as in the rules, unless the story gave it its own
	On   bool   `json:"on"`   // worn, for armor and shields
}

// Kit is a piece of gear as its owner can use it now.
type Kit struct {
	Gear
	Off  string `json:"off,omitzero"`  // why it cannot be used
	Note string `json:"note,omitzero"` // a drawback of using it
}

const packSize = 30

// gearNames are the names of all gear by id. Fists are not in it, so nobody can hand them over.
var gearNames = map[string]string{}

// Outfit gives a hero what their class starts with, also when they were made before gear was kept.
func (h *Hero) Outfit() {
	if h.Gear != nil {
		return
	}
	c := rules.Classes[h.Cls]
	for _, id := range c.Weapons {
		h.Gear = append(h.Gear, Gear{ID: id, Name: rules.Weapons[id].Name})
	}
	if c.Armor != "" {
		h.Gear = append(h.Gear, Gear{c.Armor, rules.Armor[c.Armor].Name, true})
	}
	if c.Shield {
		h.Gear = append(h.Gear, Gear{"shield", rules.Armor["shield"].Name, true})
	}
}

func (h *Hero) worn() (armor *Armor, shield bool) {
	for _, g := range h.Gear {
		if a := rules.Armor[g.ID]; g.On && a.Kind == "shield" {
			shield = true
		} else if g.On {
			armor = &a
		}
	}
	return armor, shield
}

// masters reports whether a class is trained with a weapon.
func (c *Class) masters(w *Weapon) bool {
	return !w.Martial || c.Martial == "all" || (w.Light && c.Martial != "") || (w.Finesse && c.Martial == "finesse")
}

// attack is what a hero does with a weapon.
func (s *Sheet) attack(h *Hero, c *Class, options []string, shield bool, id, name string) Attack {
	w := rules.Weapons[id]
	a := Attack{ID: id, Name: name, Dmg: w.Dmg, Ability: "str", Type: w.Type, Ranged: w.Ranged, Finesse: w.Finesse, light: w.Light, Range: max(1, w.Range/5), Long: max(1, w.Long/5), loading: w.Loading}
	if w.Reach {
		a.Range, a.Long, a.reach = 2, 2, 2
	}
	martialArts := h.Cls == "monk" && !w.Ranged && (!w.Martial || w.Light)
	if w.Ranged && !w.Finesse || ((w.Finesse || martialArts) && s.Mods["dex"] > s.Mods["str"]) {
		a.Ability = "dex"
	}
	if w.Versatile != "" && !shield {
		a.Dmg = w.Versatile
	}
	if die := h.martialDie(); martialArts && (die > 6 || a.Dmg != "1d8") {
		a.Dmg = fmt.Sprintf("1d%d", die)
	}
	if slices.Contains(options, "great") && (w.Two || w.Versatile != "" && !shield) && !w.Ranged {
		a.fix = func(v, _ int) int { return max(3, v) }
	}
	a.Bonus = s.Mods[a.Ability]
	a.Hit = a.Bonus
	if c.masters(&w) {
		a.Hit += s.Prof
		if c.Mastery {
			a.Mastery = w.Mastery
		}
	}
	if w.Ranged && slices.Contains(options, "archery") {
		a.Hit += 2
	}
	needs := "str"
	if w.Ranged {
		needs = "dex"
	}
	a.unwieldy = w.Heavy && s.Scores[needs] < 13
	return a
}

// suits tells how well a piece of gear suits a hero.
func (s *Sheet) suits(c *Class, g Gear, shield bool) Kit {
	k, w, a := Kit{Gear: g}, rules.Weapons[g.ID], rules.Armor[g.ID]
	needs := "str"
	if w.Ranged {
		needs = "dex"
	}
	switch {
	case a.Name != "" && !slices.Contains(c.Wears, a.Kind):
		k.Off = "Your class is not trained to wear this."
	case s.Scores["str"] < a.Str:
		k.Note = "Too heavy for you, so you walk two squares less."
	case a.Noisy:
		k.Note = "It is noisy, so sneaking is harder."
	case w.Two && shield:
		k.Off = "It needs both hands. Take off your shield first."
	case !c.masters(&w):
		k.Note = "Your class is not trained with this, so it hits less often."
	case w.Heavy && s.Scores[needs] < 13:
		k.Note = "Too heavy for you, so it hits less often."
	}
	return k
}

// outfit fills in the attacks and what each piece of gear is good for.
func (s *Sheet) outfit(h *Hero, options []string, shield bool) {
	c := h.class()
	s.fist = s.attack(h, &c, options, shield, "unarmed", rules.Weapons["unarmed"].Name)
	for _, g := range h.Gear {
		k := s.suits(&c, g, shield)
		if _, ok := rules.Weapons[g.ID]; ok && k.Off == "" {
			k.On = len(s.Attacks) == 0
			// Two of the same weapon are one choice in a fight.
			if !slices.ContainsFunc(s.Attacks, func(b Attack) bool { return b.ID == g.ID }) {
				s.Attacks = append(s.Attacks, s.attack(h, &c, options, shield, g.ID, g.Name))
			}
		}
		s.Kit = append(s.Kit, k)
	}
	if s.Attacks == nil || h.grappler() && h.Cls != "monk" {
		s.Attacks = append(s.Attacks, s.fist)
	}
	if slices.Contains(options, "blade") && !shield {
		w := rules.Weapons["greatsword"]
		s.Attacks = append(s.Attacks, Attack{ID: "pact", Name: "Pact weapon", Hit: s.Mods["cha"] + s.Prof, Dmg: w.Dmg, Bonus: s.Mods["cha"], Ability: "cha", Type: w.Type, Range: 1, Long: 1})
	}
}

func (h *Hero) full() bool { return len(h.Gear)+len(h.Items) >= packSize }

// receive puts something in the pack and returns its name. Gear is recognised by its name when the id is left out.
func (h *Hero) receive(name, id string) string {
	for k, n := range gearNames {
		if id == "" && strings.EqualFold(n, name) {
			name, id = n, k
		}
	}
	if id == "" {
		h.Items = append(h.Items, name)
	} else {
		h.Gear = append(h.Gear, Gear{ID: id, Name: name})
	}
	return name
}

// gear finds a piece by name: the one that is worn, or rather a spare one.
func (h *Hero) gear(name string, worn bool) int {
	is := func(g Gear) bool { return strings.EqualFold(g.Name, name) }
	if i := slices.IndexFunc(h.Gear, func(g Gear) bool { return is(g) && g.On == worn }); i >= 0 {
		return i
	}
	return slices.IndexFunc(h.Gear, is)
}

func (h *Hero) item(name string) int {
	return slices.IndexFunc(h.Items, func(x string) bool { return strings.EqualFold(x, name) })
}

var errNotOwned = bad("That is not in your pack.")

// remove takes one thing out of the pack. id is set for gear.
func (h *Hero) remove(name string) (found, id string, err error) {
	if i := h.item(name); i >= 0 {
		found = h.Items[i]
		h.Items = slices.Delete(h.Items, i, i+1)
		return found, "", nil
	}
	i := h.gear(name, false)
	if i < 0 || gearNames[h.Gear[i].ID] == "" {
		return "", "", errNotOwned
	}
	g := h.Gear[i]
	h.Gear = slices.Delete(h.Gear, i, i+1)
	return g.Name, g.ID, nil
}

// equip takes a weapon in hand, or puts armor on or off. Drawing a weapon is part
// of an attack, so it is free; a shield takes an action, and armor takes minutes.
func (g *Party) equip(s *Seat, name string) error {
	h := s.Hero
	i := h.gear(name, true)
	if i < 0 {
		return errNotOwned
	}
	piece, kit := h.Gear[i], s.Sheet().Kit[i]
	if kit.Off != "" && !piece.On {
		return bad("%s", kit.Off)
	}
	if _, ok := rules.Weapons[piece.ID]; ok {
		h.Gear = slices.Insert(slices.Delete(h.Gear, i, i+1), 0, piece)
		return nil
	}
	shield := piece.ID == "shield"
	if g.Combat != nil {
		t := g.Combat.Turn
		if !shield {
			return bad("Changing armor takes minutes. Do it after the fight.")
		}
		if t.Action == 0 {
			return bad("You have used your action.")
		}
		t.Action, t.Attacks = 0, 0
		if piece.On {
			g.event("", "%s puts the shield away.", "%s nyimpen perisainya.", h.Name)
		} else {
			g.event("", "%s raises a shield.", "%s ngangkat perisai.", h.Name)
		}
	}
	for j := range h.Gear { // one suit of armor and one shield at a time
		if (h.Gear[j].ID == "shield") == shield {
			h.Gear[j].On = false
		}
	}
	h.Gear[i].On = !piece.On
	if !shield {
		s.Effects.drop("magearmor")
	}
	return nil
}

// potionPrice is what a healing potion costs in gold.
const potionPrice = 50

// price is what a piece of gear costs in whole gold.
func price(id string) float64 { return rules.Weapons[id].Cost + rules.Armor[id].Cost }

// market reports whether the party is where it can buy and sell: the safe place where the adventure starts.
func (g *Party) market() bool {
	return g.Combat == nil && g.Camp == nil && g.Place == g.Adventure.Places[0].ID && g.Status == "playing"
}

// Ware is something for sale, and how well it suits the hero who looks at it.
type Ware struct {
	Kit
	Price int `json:"price"`
}

func (g *Party) wares(h *Hero) (all []Ware) {
	if !g.market() {
		return nil
	}
	s, c := NewSheet(h, nil), h.class()
	_, shield := h.worn()
	for id, name := range gearNames {
		if k := s.suits(&c, Gear{ID: id, Name: name}, shield); k.Off == "" || rules.Armor[id].Name == "" { // no armor that the hero cannot wear
			all = append(all, Ware{k, max(1, int(math.Ceil(price(id))))})
		}
	}
	bad := func(w Ware) int { // what suits the hero comes first
		if w.Off != "" {
			return 2
		} else if w.Note != "" {
			return 1
		}
		return 0
	}
	slices.SortFunc(all, func(a, b Ware) int { return cmp.Or(bad(a)-bad(b), a.Price-b.Price, strings.Compare(a.ID, b.ID)) })
	return all
}

// trade buys or sells one thing. Gear sells for half its price.
func (g *Party) trade(s *Seat, act Action) error {
	h := s.Hero
	if !g.market() {
		return bad("There is no shop here.")
	}
	if act.Type == "sell" {
		i := h.gear(act.Item, false)
		if i < 0 {
			return errNotOwned
		}
		gold := int(price(h.Gear[i].ID) / 2)
		if gold == 0 {
			return bad("Nobody pays gold for that.")
		}
		name, _, err := h.remove(h.Gear[i].Name)
		if err != nil {
			return err
		}
		h.Gold += gold
		g.log(Entry{T: "event", Fresh: true, With: name, Text: g.tr("%s sells %s for %d gold.", "%s ngejual %s, dapet %d emas.", h.Name, name, gold)})
		return nil
	}
	name, cost := "Healing potion", potionPrice
	if act.Item != "potion" {
		if name = gearNames[act.Item]; name == "" {
			return bad("The shop does not have that.")
		}
		cost = max(1, int(math.Ceil(price(act.Item))))
	}
	if h.Gold < cost {
		return bad("You do not have that much gold.")
	}
	if act.Item == "potion" {
		h.Potions++
	} else if h.full() {
		return bad("Your pack is full.")
	} else {
		h.receive(name, act.Item)
	}
	h.Gold -= cost
	g.log(Entry{T: "event", Fresh: true, With: name, Text: g.tr("%s buys %s for %d gold.", "%s beli %s, harganya %d emas.", h.Name, name, cost)})
	return nil
}

// pass moves gold, a healing potion or a thing from one hero to another and returns its name.
func (h *Hero) pass(to *Hero, act Action) (name string, err error) {
	switch act.Kind {
	case "gold":
		if act.Amount < 1 || act.Amount > h.Gold {
			return "", bad("You do not have that much gold.")
		}
		h.Gold -= act.Amount
		to.Gold += act.Amount
		return "", nil
	case "potion":
		if h.Potions <= 0 {
			return "", bad("No healing potions left.")
		}
		h.Potions--
		to.Potions++
		return "Healing potion", nil
	}
	if to.full() {
		return "", bad("Their pack is full.")
	}
	name, id, err := h.remove(act.Item)
	if err == nil {
		to.receive(name, id)
	}
	return name, err
}

// give hands something to a friend who is here. In a fight they must stand next to each
// other; the first time each turn is free, and after that it takes an action.
func (g *Party) give(s *Seat, act Action) error {
	x, err := g.Seat(act.Target)
	if err != nil || x == s || x.Dead {
		return bad("That friend is not here with you.")
	}
	if err := g.touches(s, x, 1); err != nil {
		return err
	}
	from, to := s.Hero, x.Hero
	if g.Combat != nil && g.Combat.Turn.Handed && g.Combat.Turn.Action == 0 {
		return bad("You have used your action.")
	}
	if i := from.gear(act.Item, false); g.Combat != nil && act.Kind == "" && from.item(act.Item) < 0 && i >= 0 && from.Gear[i].On {
		return bad("Take it off first.")
	}
	name, err := from.pass(to, act)
	if err != nil {
		return err
	}
	if g.Combat != nil {
		if t := g.Combat.Turn; t.Handed {
			t.Action, t.Attacks = 0, 0
		} else {
			t.Handed = true
		}
	}
	if act.Kind == "gold" {
		g.event("good", "%s gives %d gold to %s.", "%s ngasih %d emas ke %s.", from.Name, act.Amount, to.Name)
	} else {
		g.log(Entry{T: "event", Tone: "good", Fresh: true, With: name, Text: g.tr("%s gives %s to %s.", "%s ngasih %s ke %s.", from.Name, name, to.Name)})
	}
	return nil
}

// steal is a hero picking a friend's pocket: Sleight of Hand against the friend's passive
// Perception. A thief who is caught gets nothing, and the friend stays wary until they sleep.
func (g *Party) steal(s, x *Seat, act Action) error {
	if x == s || x.Dead {
		return bad("That friend is not here with you.")
	}
	if err := g.touches(s, x, 1); err != nil {
		return err
	}
	if act.Amount = min(act.Amount, x.Hero.Gold); act.Kind == "" {
		if i := x.Hero.gear(act.Item, false); x.Hero.item(act.Item) < 0 && i >= 0 && x.Hero.Gear[i].On {
			return errors.New("They are wearing it, so it cannot be stolen.")
		}
	}
	// Try it on copies first, so that nobody rolls for something that is not there.
	from, to := *x.Hero, *s.Hero
	from.Gear, from.Items, to.Gear, to.Items = slices.Clone(from.Gear), slices.Clone(from.Items), slices.Clone(to.Gear), slices.Clone(to.Items)
	what, err := from.pass(&to, act)
	if err != nil {
		return err
	}
	loot := what
	if act.Kind == "gold" {
		loot = g.tr("%d gold", "%d emas", act.Amount)
	}
	if x.HP > 0 && !x.Effects.has(helpless...) { // nobody notices anything while unconscious
		dc := 10 + x.Sheet().Skills["perception"]
		if x.Wary {
			dc += 5
		}
		ok, err := g.check(s, "sleight", dc, g.tr("to steal from %s", "buat nyolong dari %s", x.Hero.Name), "")
		if err != nil {
			return err
		}
		if !ok {
			x.Wary = true
			g.log(Entry{T: "event", Tone: "bad", Fresh: true, With: what, Text: g.tr("%s catches %s trying to steal %s.", "%s mergokin %s yang mau nyolong %s.", x.Hero.Name, s.Hero.Name, loot)})
			return nil
		}
	}
	if _, err := x.Hero.pass(s.Hero, act); err != nil {
		return err
	}
	g.log(Entry{T: "event", Fresh: true, With: what, Text: g.tr("%s steals %s from %s, who does not notice.", "%s nyolong %s dari %s, dan dia nggak sadar.", s.Hero.Name, loot, x.Hero.Name)})
	return nil
}

// using checks the skill or the thing a player picked for what they do, and tells the narrator how to treat it.
func (g *Party) using(s *Seat, act Action) (with, how string, err error) {
	switch {
	case act.Skill != "":
		skill, ok := rules.Skills[act.Skill]
		if !ok {
			return "", "", bad("Unknown action.")
		}
		with = skill[0]
		how = fmt.Sprintf("They chose to use the skill %s for this. Call ability_check for them with the skill %q before you narrate, unless it cannot fail or cannot work at all.\n", with, act.Skill)
	case act.Item != "":
		h := s.Hero
		if i := h.item(act.Item); i >= 0 {
			with = h.Items[i]
		} else if i := h.gear(act.Item, true); i >= 0 {
			with = h.Gear[i].Name
		} else {
			return "", "", errNotOwned
		}
		how = fmt.Sprintf("They are using %q, which is in their pack. If it is gone afterwards, call take_item.\n", noTags.Replace(with))
	default:
		return "", "", nil
	}
	if act.Text == "" {
		how += "They did not say what for, so choose what fits the scene best.\n"
	}
	if g.Combat != nil && g.Combat.Turn.Action == 0 {
		return "", "", bad("You have used your action.")
	}
	return with, how, nil
}
