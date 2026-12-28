package game

import (
	"cmp"
	"context"
	_ "embed"
	"encoding/json/v2"
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
)

// The dungeon master. Game.Run takes one player action, lets the engine
// resolve anything mechanical, then asks an AI to narrate. The AI can only
// change the game through the tools below, and the engine rolls every die.

//go:embed narrator.txt
var instructions string

//go:embed casual.txt
var casual string // how Indonesian should sound

// Narrate asks an AI for the story. It calls tools as it goes, and tell with each
// part of the story: many times while the part grows, then once with done.
type Narrate func(ctx context.Context, system, prompt string, tools []Tool, tell func(part string, done bool)) error

// NarratorError carries a message that is safe to show to players.
type NarratorError struct {
	Friendly string
	Err      error
}

func (e *NarratorError) Error() string { return e.Err.Error() }

const lostThread = "The narrator lost the thread. Nothing you did is lost."

func (g *Party) systemPrompt() string {
	a, b := g.Adventure, &strings.Builder{}
	fmt.Fprintf(b, "%s\nWrite all narration and options in %s. Keep tool arguments that are ids in English.", instructions, g.Lang)
	if g.Lang == Indonesian {
		b.WriteString("\n\n" + casual)
	}
	fmt.Fprintf(b, "\n\n<private_notes>\nAdventure: %s\nGoal the players know: %s\nThe truth: %s\nHow it ends: %s\nPlaces:\n", a.Title, a.Goal, a.Secret, a.Ending)
	for _, p := range a.Places {
		roads := make([]string, len(p.Links))
		for i, l := range p.Links {
			roads[i] = fmt.Sprintf("%s (%d minutes on foot)", l, a.walk(p.ID, l))
		}
		fmt.Fprintf(b, "- %s [id %s] leads to %s. %s", p.Name, p.ID, strings.Join(roads, ", "), p.Desc)
		if len(p.Foes) > 0 {
			fmt.Fprintf(b, " Prepared encounter: %s.", foeList(p.Foes, func(f Group) string { return fmt.Sprintf("%s (%s)", f.label(), f.Monster) }))
		}
		if c := p.Check; c != nil {
			fmt.Fprintf(b, " Suggested check: %s DC %d. Success: %s Failure: %s", c.Skill, c.DC, c.Win, c.Lose)
		}
		if p.Loot != (Loot{}) {
			fmt.Fprintf(b, " Treasure: %s.", p.Loot.list(g.Game))
		}
		b.WriteByte('\n')
	}
	b.WriteString("</private_notes>")
	return b.String()
}

func (f Group) label() string { return cmp.Or(f.Name, rules.Monsters[f.Monster].Name) }

func foeList(foes []Group, show func(Group) string) string {
	parts := make([]string, len(foes))
	for i, f := range foes {
		parts[i] = show(f)
	}
	return strings.Join(parts, ", ")
}

func heroLine(s *Seat) string {
	h, sh, b := s.Hero, s.Sheet(), &strings.Builder{}
	var skills, mods, carries, magic, state []string
	for _, k := range skillKeys {
		if slices.Contains(sh.Trained, k) {
			skills = append(skills, rules.Skills[k][0]+" "+signed(sh.Skills[k]))
		}
	}
	for _, k := range AbilityKeys {
		mods = append(mods, k+" "+signed(sh.Mods[k]))
	}
	for _, k := range sh.Kit {
		switch _, armor := rules.Armor[k.ID]; {
		case k.ID == "unarmed":
		case k.On && armor:
			carries = append(carries, k.Name+" (worn)")
		case k.On:
			carries = append(carries, k.Name+" (in hand)")
		default:
			carries = append(carries, k.Name)
		}
	}
	carries = append(append(carries, fmt.Sprintf("%d healing potion(s)", h.Potions), fmt.Sprintf("%d gold", h.Gold)), h.Items...)
	for _, id := range slices.Concat(sh.Cantrips, sh.Spells) {
		magic = append(magic, rules.Spells[id].Name)
	}
	if s.Dead {
		state = append(state, "out of the adventure")
	} else if s.HP <= 0 {
		state = append(state, "unconscious")
	}
	for _, e := range s.Effects {
		if e.ID == "form" {
			state = append(state, "in the shape of an animal: "+rules.Monsters[e.Src].Name)
		} else if e.ID != "meta" && e.ID != "trick" {
			state = append(state, e.ID)
		}
	}
	fmt.Fprintf(b, "- %s [id %s], level %d %s, %s. HP %d/%d, AC %d. Skills: %s. Abilities: %s. Carries: %s.", h.Name, s.ID, h.Level, h.describe(), strings.ToLower(rules.Backgrounds[h.Background].Name), s.HP, sh.HPMax, sh.AC, strings.Join(skills, ", "), strings.Join(mods, " "), strings.Join(carries, ", "))
	if magic != nil {
		fmt.Fprintf(b, " Magic: %s.", strings.Join(magic, ", "))
	}
	fmt.Fprintf(b, " Features: %s.", strings.Join(sh.Features, ", "))
	if state != nil {
		fmt.Fprintf(b, " Now: %s.", strings.Join(state, ", "))
	}
	if h.Bio != "" {
		fmt.Fprintf(b, " The player describes them as: %q", cut(h.Bio, 300))
	}
	return b.String()
}

func (e *Entry) line() string {
	switch e.T {
	case "narration":
		return "Narrator: " + e.Text
	case "say":
		if e.With != "" {
			return e.Who + " (player, using " + e.With + "): " + e.Text
		}
		return e.Who + " (player): " + e.Text
	case "event", "roll":
		return "[" + e.Text + "]"
	}
	return "" // errors are not part of the story
}

func (g *Party) userPrompt(now string) string {
	var old, fresh []string
	for _, e := range g.Log {
		if !g.knows(e) {
			continue
		}
		if e.Fresh {
			fresh = append(fresh, e.Text)
		} else if l := e.line(); l != "" {
			if only := g.witnesses(e); len(only) < len(g.Seats) {
				l += " (only " + g.nameList(only) + " was there and knows this)"
			}
			old = append(old, l)
		}
	}
	old = old[max(0, len(old)-26):]
	p, b := g.here(), &strings.Builder{}
	fmt.Fprintf(b, "<story_so_far>\n%s\n</story_so_far>\n\n", cmp.Or(strings.Join(old, "\n"), "The adventure is just beginning."))
	fmt.Fprintf(b, "<remembered>\n%s\n</remembered>\n\n", cmp.Or(strings.Join(g.Notes, "\n"), "Nothing yet."))
	var roads []string
	for _, id := range g.reachable() {
		roads = append(roads, fmt.Sprintf("%s [%s], %d minutes on foot", g.place(id).Name, id, g.minutes(id)))
	}
	fmt.Fprintf(b, "<current_state>\nTime: %s. Walked since the last sleep: %d of %d minutes.\n", g.clock(g.At), g.Walked, dayWalk)
	if g.Camp != nil {
		b.WriteString(p.Desc + "\n")
	}
	fmt.Fprintf(b, "Place: %s [id %s]. Reachable: %s.\nPlaces visited: %s. Dangers dealt with at: %s.\n", p.Name, p.ID, cmp.Or(strings.Join(roads, ", "), "nowhere until the fight ends"), strings.Join(g.Seen, ", "), cmp.Or(strings.Join(g.Cleared, ", "), "none"))
	if prep := g.prepared(); prep != nil && g.Combat == nil {
		fmt.Fprintf(b, "Prepared encounter here, not yet triggered: %s.\n", foeList(prep, func(f Group) string { return fmt.Sprintf("%d %s", f.Count, f.label()) }))
	} else {
		b.WriteString("No prepared encounter is waiting here.\n")
	}
	if g.treasure() {
		b.WriteString("The treasure here has not been claimed. Use take_treasure when the heroes earn it.\n")
	}
	b.WriteString("Heroes:\n")
	for _, s := range g.Seats {
		b.WriteString(heroLine(s) + "\n")
	}
	if c := g.Combat; c != nil {
		next := "nobody"
		if s := g.Acting(); s != nil {
			next = s.Hero.Name
		}
		fmt.Fprintf(b, "Fight, round %d. Next to act: %s. Foes:\n", c.Round, next)
		for _, f := range c.Foes {
			state := fmt.Sprintf("HP %d/%d", f.HP, f.Max)
			if f.Fled {
				state = "fled"
			} else if f.HP <= 0 {
				state = "defeated"
			}
			for _, e := range f.Effects {
				state += ", " + e.ID
			}
			if near := g.nextTo(f); near != "" {
				state += ", standing next to " + near
			}
			fmt.Fprintf(b, "- %s [id %s] %s\n", f.Name, f.ID, state)
		}
	} else {
		b.WriteString("No fight is going on.\n")
		if s := g.Acting(); s != nil {
			fmt.Fprintf(b, "The players take turns. Next to act: %s. End with something for %s to react to, and write the OPTIONS for them.\n", s.Hero.Name, s.Hero.Name)
		}
	}
	if g.Status != "playing" {
		fmt.Fprintf(b, "The adventure is over: %s.\n", g.Status)
	}
	b.WriteString("</current_state>\n\n")
	b.WriteString(g.elsewhere())
	if fresh != nil {
		fmt.Fprintf(b, "<events_to_narrate>\n%s\n</events_to_narrate>\n\n", strings.Join(fresh, "\n"))
	}
	lang := g.Lang
	if lang == Indonesian {
		lang = "casual spoken Indonesian (nggak, udah, lagi, aja), even where the story so far sounds formal"
	}
	fmt.Fprintf(b, "%s\n\nWrite the narration in %s, and finish with the OPTIONS line.", now, lang)
	return b.String()
}

/* ---------- tools the AI may use ---------- */

type Tool struct {
	Name        string
	Description string
	Schema      map[string]any
	Run         func(input []byte) (string, error)
}

// args holds the inputs of every tool.
type args struct {
	Hero, Skill, Why, Mode, Ability, Damage, Target, Kind, Dice, Type, Spell, Foe, Condition, How, Place, Heroes, Item, Gear, Fact, Outcome, Epilogue string

	DC, Gold, Minutes Num
	DamageType        string `json:"damage_type"`
	Foes              []Group
}

// read checks the input against the schema, so the AI gets a clear correction.
func (t Tool) read(input []byte) (in args, err error) {
	var given map[string]any
	if err := json.Unmarshal(input, &given); err != nil {
		return in, errors.New("The arguments were not valid JSON. Call the tool again.")
	}
	for _, k := range t.Schema["required"].([]string) {
		if given[k] == nil {
			return in, fmt.Errorf("Missing %q.", k)
		}
	}
	for k, p := range t.Schema["properties"].(schema) {
		allowed, _ := p.(schema)["enum"].([]string)
		if v, ok := given[k]; ok && allowed != nil && !slices.Contains(allowed, fmt.Sprint(v)) {
			return in, fmt.Errorf("%q must be one of: %s", k, strings.Join(allowed, ", "))
		}
	}
	return in, json.Unmarshal(input, &in, json.MatchCaseInsensitiveNames(true))
}

func (g *Party) tools(actor *Seat) []Tool {
	text := func(description string) schema { return schema{"type": "string", "description": description} }
	num := func(description string) schema { return schema{"type": "integer", "description": description} }
	var list []Tool
	// Every tool answers with its own words, if any, and the events it caused.
	add := func(name, description string, properties schema, optional []string, run func(args) (string, error)) {
		sc := object(properties)
		sc["required"] = slices.DeleteFunc(sc["required"].([]string), func(k string) bool { return slices.Contains(optional, k) })
		t := Tool{Name: name, Description: description, Schema: sc}
		t.Run = func(input []byte) (string, error) {
			in, err := t.read(input)
			if err != nil {
				return "", err
			}
			if g.Status != "playing" && name != "finish_adventure" {
				return "", errors.New("The adventure is over. Narrate the closing scene.")
			}
			from := g.Seq
			said, err := run(in)
			if err != nil {
				return "", err
			}
			out := []string{said}
			for _, e := range g.Log {
				if e.ID > from && g.knows(e) {
					out = append(out, e.Text)
				}
			}
			if c := g.Combat; c == nil {
				out = append(out, "No fight is going on.")
			} else if next := g.Acting(); next != nil {
				out = append(out, fmt.Sprintf("Fight, round %d. Next to act: %s.", c.Round, next.Hero.Name))
			}
			return strings.TrimSpace(strings.Join(out, "\n")), nil
		}
		list = append(list, t)
	}
	hero := func(v string) (*Seat, error) {
		var names []string
		for _, s := range g.Seats {
			if s.ID == v || strings.EqualFold(s.Hero.Name, v) {
				return s, nil
			}
			names = append(names, fmt.Sprintf("%s [%s]", s.Hero.Name, s.ID))
		}
		return nil, fmt.Errorf("Unknown hero %q. Heroes: %s", v, strings.Join(names, ", "))
	}
	foe := func(id string) *Foe {
		if g.Combat != nil {
			for _, f := range g.Combat.living() {
				if f.ID == id {
					return f
				}
			}
		}
		return nil
	}
	places := make([]string, len(g.Adventure.Places))
	for i, p := range g.Adventure.Places {
		places[i] = p.ID
	}

	add("ability_check", "Roll a skill or ability check for a hero. Use it before narrating any uncertain outcome.",
		schema{"hero": text("Hero id"), "skill": oneOf("Skill or ability", slices.Concat(skillKeys, AbilityKeys)...), "dc": num("Difficulty from 5 to 25"), "why": text("What they are attempting, under 8 words"), "mode": oneOf("How favourable the situation is", "normal", "advantage", "disadvantage")}, []string{"mode"},
		func(in args) (string, error) {
			s, err := hero(in.Hero)
			if err == nil {
				_, err = g.check(s, in.Skill, int(in.DC), cut(in.Why, 80), in.Mode)
			}
			return "", err
		})
	add("saving_throw", "A hero resists a trap, spell or hazard. Optional damage is applied on a failure, and half on a success.",
		schema{"hero": text("Hero id"), "ability": oneOf("Ability", AbilityKeys...), "dc": num("Difficulty from 8 to 18"), "why": text("The danger, under 8 words"), "damage": text("Damage dice such as 2d6, or empty"), "damage_type": text("Such as fire, poison or bludgeoning")}, []string{"damage", "damage_type"},
		func(in args) (string, error) {
			s, err := hero(in.Hero)
			if err != nil {
				return "", err
			}
			why := cut(in.Why, 80)
			dmg := min(roll(in.Damage, false), 12*s.Hero.Level)
			if g.heroSave(s, in.Ability, clamp(int(in.DC), 5, 20), why, false) {
				dmg /= 2
			}
			if dmg > 0 {
				dmg = g.hurtHero(s, dmg, in.DamageType, why)
				g.event("bad", "%s takes %d damage.", "%s kena %d damage.", s.Hero.Name, dmg)
			}
			return "", nil
		})
	add("change_hp", "Damage or heal one hero or foe outside the normal attack buttons, for example a chandelier dropped on a goblin or a healer’s help.",
		schema{"target": text("Hero id or foe id"), "kind": oneOf("Direction", "damage", "heal"), "dice": text("Dice such as 2d6"), "type": text("Damage type"), "why": text("Cause, under 8 words")}, []string{"type"},
		func(in args) (string, error) {
			n, why := min(30, roll(in.Dice, false)), cut(in.Why, 80)
			if f := foe(in.Target); f != nil {
				if in.Kind == "heal" {
					f.HP = min(f.Max, f.HP+n)
					return fmt.Sprintf("%s now has %d HP.", f.Name, f.HP), nil
				}
				g.event("", "%s takes %d damage (%s).", "%s kena %d damage (%s).", f.Name, n, why)
				g.hurtFoe(f, n, cmp.Or(in.Type, "bludgeoning"))
				return "", nil
			}
			s, err := hero(in.Target)
			if err != nil {
				return "", err
			}
			if in.Kind == "heal" {
				g.event("good", "%s regains %d HP.", "HP %s pulih %d.", s.Hero.Name, s.heal(n))
			} else {
				n = g.hurtHero(s, n, in.Type, why)
				g.event("bad", "%s takes %d damage (%s).", "%s kena %d damage (%s).", s.Hero.Name, n, why)
			}
			return "", nil
		})
	add("cast_described_spell", "Call this first when a player describes casting a spell in words. It checks that the hero knows it and spends the slot. If it fails, the spell fizzles.",
		schema{"hero": text("Hero id"), "spell": oneOf("Spell id", spellKeys...)}, nil,
		func(in args) (string, error) {
			s, err := hero(in.Hero)
			if err == nil {
				err = g.spendSpell(s, in.Spell)
			}
			return "", err
		})
	add("set_condition", "Put a condition on a foe after a successful trick, or make it flee or surrender.",
		schema{"foe": text("Foe id"), "condition": oneOf("Condition", "prone", "restrained", "stunned", "exposed", "flees")}, nil,
		func(in args) (string, error) {
			f := foe(in.Foe)
			if f == nil {
				return "", errors.New("No such foe standing.")
			}
			if in.Condition == "flees" {
				f.Fled = true
				g.event("good", "%s is out of the fight.", "%s udah nggak ikut bertarung.", f.Name)
			} else {
				g.condition(f, Effect{ID: in.Condition, Once: true, DC: 12})
			}
			return "", nil
		})
	add("start_fight", "Begin combat. Leave foes empty to use the encounter prepared for this place. The engine rolls initiative, and foes who win it act at once.",
		schema{"foes": schema{"type": "array", "description": "Only for an improvised encounter", "items": object(schema{"monster": oneOf("Monster id", monsterKeys...), "count": num("How many"), "name": text("Story name")})}}, []string{"foes"},
		func(in args) (string, error) {
			foes := in.Foes
			if len(foes) == 0 {
				foes = g.prepared()
			}
			if foes == nil {
				return "", errors.New("There is no prepared encounter here. Give a list of foes.")
			}
			return "", g.startFight(foes)
		})
	add("finish_turn", "In a fight, end the current hero’s turn after you resolved an improvised action. The foes act and you get the results.", schema{}, nil,
		func(args) (string, error) {
			g.endTurn()
			return "", nil
		})
	add("settle_place", "Mark the danger here as solved without a fight, or end a running fight by truce or escape. Gives the party the same XP.",
		schema{"how": text("How it was solved, under 12 words")}, nil,
		func(in args) (string, error) {
			xp := 0
			if g.Combat != nil {
				for _, f := range g.Combat.Foes {
					xp += f.monster().XP
				}
				g.endFight()
			} else {
				for _, f := range g.prepared() {
					xp += rules.Monsters[f.Monster].XP * int(f.Count)
				}
			}
			if here := g.here().ID; slices.Contains(g.Cleared, here) {
				return "Already settled.", nil
			} else {
				g.Cleared = append(g.Cleared, here)
			}
			xp /= len(g.Seats)
			g.event("good", "Solved: %s. Everyone gains %d XP.", "Beres: %s. Semua dapet %d XP.", strings.TrimRight(cut(in.How, 100), "."), xp)
			g.giveXP(xp)
			return "", nil
		})
	add("move_party", "Move the party to a neighbouring place when their action takes them there. Walking takes time, and a long trip may end in a camp on the way.",
		schema{"place": oneOf("Place id", places...), "heroes": text("Only when they split up: the ids of the heroes who go, separated by commas. The others stay. Empty means everyone goes")}, []string{"heroes"},
		func(in args) (string, error) {
			var stay []*Seat
			if in.Heroes != "" {
				stay = slices.Clone(g.Seats)
				for id := range strings.SplitSeq(in.Heroes, ",") {
					s, err := hero(strings.TrimSpace(id))
					if err != nil {
						return "", err
					}
					stay = slices.DeleteFunc(stay, func(x *Seat) bool { return x == s })
				}
				if slices.Contains(stay, actor) {
					return "", fmt.Errorf("%s must be one of those who go. The others decide for themselves.", actor.Hero.Name)
				}
			}
			_, err := g.travel(in.Place, stay)
			if err != nil {
				return "", err
			}
			return fmt.Sprintf("Now at %s: %s It is %s.", g.here().Name, g.here().Desc, g.clock(g.At)), nil
		})
	add("pass_time", "Let time pass without travelling or resting, when the heroes wait or do something that takes long.",
		schema{"minutes": num("Minutes, from 10 to 480")}, nil,
		func(in args) (string, error) {
			if g.Combat != nil {
				return "", errors.New("Finish the fight first.")
			}
			if g.behind() != nil {
				return "", errAhead
			}
			g.At += clamp(int(in.Minutes), 10, 480)
			return "It is now " + g.clock(g.At) + ".", nil
		})
	add("take_treasure", "Give the party the treasure written for this place.", schema{}, nil,
		func(args) (string, error) {
			if !g.claim() {
				return "", errors.New("There is no unclaimed treasure here.")
			}
			return "", nil
		})
	add("give_item", "Give a hero a small story item, a weapon or armor, or a little gold, that came from the scene, never something that another hero owns. Use negative gold when they pay.",
		schema{"hero": text("Hero id"), "item": text("Item name, or empty"), "gear": oneOf("What the item counts as, when heroes can fight with it or wear it", append(slices.Sorted(maps.Keys(gearNames)), "none")...), "gold": num("Gold, from -200 to 25")}, []string{"item", "gear", "gold"},
		func(in args) (string, error) {
			s, err := hero(in.Hero)
			if err != nil {
				return "", err
			}
			h, item, gold := s.Hero, cut(in.Item, 60), max(-s.Hero.Gold, min(25, int(in.Gold)))
			if in.Gear == "none" {
				in.Gear = ""
			}
			if item = cmp.Or(item, gearNames[in.Gear]); item != "" {
				if h.full() {
					return "", errors.New("Their pack is full.")
				}
				item = h.receive(item, in.Gear)
				g.log(Entry{T: "event", Tone: "good", Fresh: true, With: item, Text: g.tr("%s receives %s.", "%s dapet %s.", h.Name, item)})
			}
			h.Gold += gold
			if gold > 0 {
				g.event("good", "%s gains %d gold.", "%s dapet %d emas.", h.Name, gold)
			} else if gold < 0 {
				g.event("", "%s pays %d gold.", "%s bayar %d emas.", h.Name, -gold)
			}
			return "", nil
		})
	add("take_item", "Take one thing out of a hero’s pack when it is used up, lost, broken or handed to someone who is not a hero.",
		schema{"hero": text("Hero id"), "item": text("Its name, exactly as on their sheet")}, nil,
		func(in args) (string, error) {
			s, err := hero(in.Hero)
			if err != nil {
				return "", err
			}
			name, _, err := s.Hero.remove(in.Item)
			if err != nil {
				return "", err
			}
			g.log(Entry{T: "event", Fresh: true, With: name, Text: g.tr("%s no longer has %s.", "%s udah nggak punya %s.", s.Hero.Name, name)})
			return "", nil
		})
	// Both move a thing for good, so it never ends up in two packs.
	between := func(in args) (*Seat, Action, error) {
		x, err := hero(in.Hero)
		if err != nil {
			return nil, Action{}, err
		}
		act := Action{Target: x.ID, Item: in.Item, Amount: int(in.Gold)}
		if in.Item == "" {
			act.Kind = "gold"
		} else if strings.Contains(strings.ToLower(in.Item), "healing potion") {
			act.Kind = "potion"
		}
		return x, act, nil
	}
	tried := false
	add("steal", fmt.Sprintf("%s secretly takes one thing or some gold from another hero. The engine rolls Sleight of Hand against the other hero’s Perception, so do not call ability_check for it. If it works, the thing moves from one pack to the other.", actor.Hero.Name),
		schema{"hero": text("Id of the hero who is robbed"), "item": text("Its name, exactly as on their sheet. Empty for gold"), "gold": num("How much gold, when they steal gold")}, []string{"item", "gold"},
		func(in args) (string, error) {
			if tried {
				return "", errors.New("They already tried to steal. Narrate how it went.")
			}
			x, act, err := between(in)
			if err == nil {
				err = g.steal(actor, x, act)
			}
			tried = err == nil
			return "", err
		})
	add("hand_over", fmt.Sprintf("%s gives one of their own things or some of their gold to another hero.", actor.Hero.Name),
		schema{"hero": text("Id of the hero who gets it"), "item": text("Its name, exactly as on the giver’s sheet. Empty for gold"), "gold": num("How much gold, when they give gold")}, []string{"item", "gold"},
		func(in args) (string, error) {
			_, act, err := between(in)
			if err == nil {
				err = g.give(actor, act)
			}
			return "", err
		})
	add("rest", "The party rests. A short rest is an hour, a long rest is a night and needs somewhere safe.",
		schema{"kind": oneOf("Kind", "short", "long")}, nil,
		func(in args) (string, error) { return "", g.rest(in.Kind == "long") })
	add("remember", "Save one fact that must stay true for the rest of the adventure.",
		schema{"fact": text("One short sentence")}, nil,
		func(in args) (string, error) {
			note := "- " + cut(in.Fact, 240)
			if len(g.Parties) > 1 {
				note += " (only " + g.names() + " knows)"
			}
			g.Notes = append(g.Notes, note)
			g.Notes = g.Notes[max(0, len(g.Notes)-40):]
			return "Saved.", nil
		})
	add("finish_adventure", "End the adventure, only when the ending in your notes has been reached or the party gives up for good.",
		schema{"outcome": oneOf("Outcome", "victory", "defeat"), "epilogue": text("One sentence for the record")}, nil,
		func(in args) (string, error) {
			if g.Combat != nil {
				return "", errors.New("Finish the fight first.")
			}
			g.finish(in.Outcome == "victory", in.Epilogue)
			return "", nil
		})
	return list
}

// Some models translate the word OPTIONS along with the story.
var (
	optionsLine = regexp.MustCompile(`(?s)\n?\s*\**(?:OPTIONS\b|(?:OPSI|PILIHAN)\s*:):?\**\s*:?(.*)$`)
	halfOptions = regexp.MustCompile(`\n[\s*]*([A-Z]{1,7})$`)
)

// Finished reports whether the narrator closed the story with its OPTIONS line.
func Finished(text string) bool { return optionsLine.MatchString(text) }

// splitOptions takes the closing OPTIONS line off the story. Safe on half-streamed text.
func splitOptions(text string) (story string, options []string) {
	if m := optionsLine.FindStringSubmatchIndex(text); m != nil {
		for o := range strings.SplitSeq(text[m[2]:m[3]], "|") {
			if o = cut(strings.NewReplacer("*", " ", "\n", " ").Replace(o), 80); o != "" && len(options) < 3 {
				options = append(options, o)
			}
		}
		return strings.TrimSpace(text[:m[0]]), options
	}
	if m := halfOptions.FindStringSubmatchIndex(text); m != nil {
		for _, word := range []string{"OPTIONS", "OPSI", "PILIHAN"} {
			if strings.HasPrefix(word, text[m[2]:m[3]]) {
				text = text[:m[0]]
				break
			}
		}
	}
	return strings.TrimSpace(text), nil
}

/* ---------- one turn ---------- */

var noTags = strings.NewReplacer("<", "", ">", "")

// Run plays one action. Besides the button presses, its type can be begin, join,
// say, move, rest or retry. narrate is nil in practice mode. onChange is called
// when players should see the game again, onText while the narrator speaks.
func (g *Party) Run(ctx context.Context, s *Seat, act Action, narrate Narrate, onChange func(), onText func(string)) error {
	if g.Status != "playing" && act.Type != "retry" {
		return bad("This adventure is over.")
	}
	who, now, improvised := s.Hero.Name, "", false
	g.roller = s
	act.Text = cut(noTags.Replace(act.Text), 600)
	opening := "Open the adventure. Set the scene at the starting place, using this opening as your base and weaving in the heroes: " + g.Adventure.Intro
	if (act.Type == "move" || act.Type == "rest") && g.Combat == nil && !g.isTurn(s) {
		return bad("Wait for your turn.")
	}
	if act.Type == "say" && act.Skill == "stealth" && g.Combat != nil {
		act = Action{Type: "ability", ID: "hide"} // the rules have an action for that
	}
	switch act.Type {
	case "begin":
		now = opening
	case "join":
		g.event("good", "%s joins the party.", "%s ikut gabung.", who)
		now = fmt.Sprintf("Bring %s into the scene in a natural way, in a few sentences.", who)
	case "retry":
		now = opening
		if slices.ContainsFunc(g.Log, func(e *Entry) bool { return e.T == "narration" && g.knows(e) }) {
			now = "Continue from the events above. If a player action was left unanswered, answer it."
		}
	case "move":
		var stay []*Seat
		if act.Alone {
			stay = slices.DeleteFunc(slices.Clone(g.Seats), func(x *Seat) bool { return x == s })
		}
		first, err := g.travel(act.Place, stay)
		if err != nil {
			return err
		}
		g.pass()
		visit := "again"
		if first {
			visit = "for the first time"
		}
		switch {
		case g.Combat != nil:
			now = fmt.Sprintf("%s reaches %s in the middle of a fight and joins it. Narrate the arrival, then leave it on the next hero to act.", who, g.here().Name)
		case g.Camp != nil && d(6) == 1:
			now = "The heroes make camp for the night. Describe it, then something dangerous comes: call start_fight with a few foes that fit the area and are weak enough for this many heroes."
		case g.Camp != nil:
			now = "The heroes make camp for the night. Describe the evening. A sound, a visitor or a talk by the fire may happen, but no fight unless they look for one. They can sleep, or do something first."
		default:
			now = fmt.Sprintf("The heroes have arrived at %s %s. Describe the way there in a sentence, then the arrival. If an encounter is waiting, either build tension and leave room for a clever approach, or call start_fight if the foes would attack on sight.", g.here().Name, visit)
		}
	case "catchup":
		if err := g.catchUp(); err != nil {
			return err
		}
		onChange()
		return nil
	case "rest":
		if err := g.rest(act.Kind == "long"); err != nil {
			return err
		}
		g.pass()
		now = "It is now " + g.clock(g.At) + ". Narrate the rest briefly. Something small may happen, but do not undo its benefits."
	case "say":
		switch {
		case act.Text == "" && act.Skill == "" && act.Item == "":
			return bad("Say or do something first.")
		case s.HP <= 0:
			return bad("%s is unconscious.", who)
		case !g.isTurn(s):
			return bad("Wait for your turn.")
		}
		with, how, err := g.using(s, act)
		if err != nil {
			return err
		}
		g.log(Entry{T: "say", Who: who, Text: act.Text, With: with})
		improvised = g.Combat != nil
		now = fmt.Sprintf("<player_action hero=%q id=%q>%s</player_action>\n%s", noTags.Replace(who), s.ID, act.Text, how)
		if improvised {
			now += "This is an improvised action in the fight. Resolve it with tools, call finish_turn, then narrate."
		} else {
			now += "Respond to this action."
			g.pass()
		}
	default:
		ended, story, err := g.heroAct(s, act)
		if err != nil {
			return err
		}
		switch {
		case story:
			improvised = g.Combat != nil
			now = who + " cast a story spell. Work out its effect fairly from the spell’s usual rules."
			if act.Text != "" {
				now += " What it is for: <player_action>" + act.Text + "</player_action>"
			}
			if improvised {
				now += " Then call finish_turn and narrate."
			} else {
				g.pass()
			}
		case !ended:
			return nil // the hero can still do more, so there is nothing to tell yet
		case g.Combat != nil:
			now = "Narrate these fight events, then leave it on the next hero to act."
		default:
			now = "The fight is over. Narrate how it ended and what the heroes notice next."
		}
	}
	onChange()
	if narrate == nil {
		g.practice(s, act, improvised)
		g.told(g.Seq)
		return nil
	}

	round, at, passed := 0, 0, false
	if g.Combat != nil {
		round, at = g.Combat.Round, g.Combat.At
	}
	tools := g.tools(s)
	for i := range tools {
		t := &tools[i]
		run := t.Run
		t.Run = func(input []byte) (string, error) {
			// Only an improvised action has a turn to finish, and only once. Otherwise a hasty narrator would skip the next hero.
			if t.Name == "finish_turn" {
				if !improvised || passed {
					return "There is no turn to finish now. The next hero acts for themselves. Narrate what happened.", nil
				}
				passed = true
			}
			defer onChange()
			return run(input)
		}
	}
	system, prompt := g.systemPrompt(), g.userPrompt(now)
	g.told(g.Seq)
	var options []string
	growing := ""
	err := narrate(ctx, system, prompt, tools, func(part string, done bool) {
		text, next := splitOptions(part)
		if !done {
			growing = text
			onText(text)
			return
		}
		growing = ""
		if next != nil {
			options = next
		}
		// What players have read stays, also when dice or a fight come after it.
		if text != "" {
			g.log(Entry{T: "narration", Text: text})
			onChange()
		}
	})
	if err != nil {
		if growing != "" {
			g.log(Entry{T: "narration", Text: growing})
		}
		// Keep the facts, and let the players ask the narrator to pick up the thread.
		var ne *NarratorError
		if !errors.As(err, &ne) {
			ne = &NarratorError{lostThread, err}
		}
		g.log(Entry{T: "error", Text: ne.Friendly})
		g.Stuck = true
		return ne
	}
	g.Stuck, g.Options = false, options
	g.told(g.Seq)
	// The AI resolved an improvised action but forgot to pass the turn.
	if improvised && g.Combat != nil && round == g.Combat.Round && at == g.Combat.At {
		g.endTurn()
	}
	return nil
}

// told marks the log as narrated up to an entry.
func (g *Party) told(id int) {
	for _, e := range g.Log {
		if e.ID <= id && g.knows(e) {
			e.Fresh = false
		}
	}
}

/* ---------- practice mode: a simple built-in narrator ---------- */

var attackWords = regexp.MustCompile(`(?i)attack|fight|kill|charge`)

func (g *Party) practice(s *Seat, act Action, improvised bool) {
	p := g.here()
	say := func(text string) { g.log(Entry{T: "narration", Text: text}) }
	threat := func() {
		if foes := g.prepared(); foes != nil {
			g.startFight(foes) // cannot fail: the foes come from the adventure
		}
	}
	switch {
	case act.Type == "begin" || act.Type == "retry":
		say(g.Adventure.Intro)
	case act.Type == "move":
		say(p.Desc)
		if p.Check == nil || !p.Check.Solves {
			threat()
		}
	case improvised:
		g.check(s, cmp.Or(act.Skill, "acrobatics"), 12, "a daring move", "")
		g.endTurn()
	case act.Type == "say":
		key := "check:" + p.ID
		if attackWords.MatchString(act.Text) && g.prepared() != nil {
			threat()
		} else if p.Check == nil || slices.Contains(g.Done, key) {
			say("Nothing new turns up here. The path onward is waiting.")
		} else {
			g.Done = append(g.Done, key)
			if ok, _ := g.check(s, cmp.Or(act.Skill, p.Check.Skill), int(p.Check.DC), "at "+p.Name, ""); !ok {
				say(p.Check.Lose)
				threat()
			} else {
				say(p.Check.Win)
				if p.Check.Solves {
					g.Cleared = union(g.Cleared, []string{p.ID})
				}
				if g.prepared() == nil {
					g.claim()
				}
			}
		}
	}
	g.Stuck, g.Options = false, nil
	if g.Combat != nil {
		return
	}
	if slices.Contains(g.Cleared, p.ID) {
		g.claim()
	}
	if slices.Contains(g.Cleared, g.Adventure.Finale) {
		g.finish(true, g.Adventure.Ending)
		say("The danger has passed. Word travels ahead of you, and by the time you are home there is a table laid, a fire lit and a new song with your names in it.")
	} else {
		g.Options = []string{"Look around carefully", "Talk to whoever is here", "Search for anything useful"}
	}
}

/* ---------- what players see ---------- */

type seatView struct {
	*Seat
	Sheet     *Sheet     `json:"sheet"`
	Abilities []Ability  `json:"abilities"`
	Castable  []string   `json:"castable"`
	Choices   []Decision `json:"choices"`
}

type placeView struct {
	ID    string   `json:"id"`
	Name  string   `json:"name"` // empty until the party has heard of it
	Scene string   `json:"scene"`
	X     Num      `json:"x"`
	Y     Num      `json:"y"`
	Links []string `json:"links"`
}

type adventureView struct {
	Theme  string      `json:"theme"`
	Goal   string      `json:"goal"`
	Places []placeView `json:"places"`
}

// lookView is what friends who are elsewhere may know about a hero.
type lookView struct {
	ID      string `json:"id"`
	Player  string `json:"player"`
	Name    string `json:"name"`
	Species string `json:"species"`
	Cls     string `json:"cls"`
	Look    int    `json:"look"`
}

type groupView struct {
	Heroes   []lookView `json:"heroes"`
	Place    string     `json:"place"`
	At       int        `json:"at"`
	Busy     bool       `json:"busy"`
	Fighting bool       `json:"fighting"`
	Away     int        `json:"away"`   // minutes on foot from the player
	Behind   bool       `json:"behind"` // the player must wait for them
}

// roadView is a trip the party could make now.
type roadView struct {
	To      string `json:"to"`
	KM      int    `json:"km"`
	Minutes int    `json:"minutes"`
	Arrive  int    `json:"arrive"`
	Camp    bool   `json:"camp"` // it takes a night on the way
}

// View is the game as JSON for one player in this party: no secrets, no places they have not heard of, and nothing about what happens elsewhere.
func (g *Party) View(player string) []byte {
	v := struct {
		*Game
		*Party
		Adventure adventureView `json:"adventure"`
		Seats     []seatView    `json:"seats"`
		Log       []*Entry      `json:"log"`
		Place     string        `json:"place"`
		Groups    []groupView   `json:"groups"` // the player's own first
		Roads     []roadView    `json:"roads"`
		Turn      *Turn         `json:"turn"` // outside fights
		Board     *boardView    `json:"board"`
		Shop      []Ware        `json:"shop"` // what the player can buy here
		// These hide what only the server may know.
		Notes   struct{} `json:"notes,omitempty"`
		Parties struct{} `json:"parties,omitempty"`
		Camp    struct{} `json:"camp,omitempty"`
		Done    struct{} `json:"done,omitempty"`
	}{Game: g.Game, Party: g, Adventure: adventureView{Theme: g.Adventure.Theme, Goal: g.Adventure.Goal}, Place: g.here().ID, Log: []*Entry{}}
	if s := g.Acting(); s != nil && g.Combat == nil {
		v.Turn = &Turn{ID: s.ID, Action: 1}
		if g.Roll != nil {
			v.Turn.ID = g.Roll.ID // the turn has moved on for the narrator, but not for players while the die is out
		}
	}
	if s := g.Acting(); s != nil && g.Combat != nil && s.ID == player {
		v.Board = g.board(s)
	}
	near := g.here()
	show := func(p *Place) {
		pv := placeView{ID: p.ID, X: p.X, Y: p.Y, Links: p.Links}
		if p == near || slices.Contains(g.Seen, p.ID) || slices.Contains(near.Links, p.ID) {
			pv.Name, pv.Scene = p.Name, p.Scene
		}
		v.Adventure.Places = append(v.Adventure.Places, pv)
	}
	for _, p := range g.Adventure.Places {
		show(p)
	}
	if g.Camp != nil {
		show(near)
	}
	for _, e := range g.Log {
		if e.seenBy(player) {
			v.Log = append(v.Log, e)
		}
	}
	slow := g.behind()
	for _, o := range g.Parties {
		gv := groupView{Place: o.here().ID, At: o.At, Busy: o.Busy, Fighting: o.Combat != nil, Behind: slices.Contains(slow, o)}
		for _, s := range o.Seats {
			h := s.Hero
			gv.Heroes = append(gv.Heroes, lookView{s.ID, s.Player, h.Name, h.Species, h.Cls, h.Look})
		}
		if o == g {
			v.Groups = append([]groupView{gv}, v.Groups...)
			continue
		}
		gv.Away = g.away(o)
		if o.Camp != nil && g.Camp == nil {
			gv.Place = o.Camp.To // only the campers have the camp on their map
		}
		v.Groups = append(v.Groups, gv)
	}
	for _, l := range g.reachable() {
		m := g.minutes(l)
		r := roadView{To: l, KM: (m*48 + 300) / 600, Minutes: m, Arrive: g.At + m, Camp: g.Walked+m > dayWalk}
		if today := dayWalk - g.Walked; r.Camp {
			r.Arrive = wake(g.At+today) + m - today
		}
		v.Roads = append(v.Roads, r)
	}
	for _, s := range g.Seats {
		sv := seatView{Seat: s, Sheet: s.Sheet(), Abilities: g.abilities(s), Choices: s.Hero.Decisions(s.Rested)}
		for _, id := range slices.Concat(sv.Sheet.Cantrips, sv.Sheet.Spells) {
			if s.canCast(id) || rules.Spells[id].Ritual && g.Combat == nil {
				sv.Castable = append(sv.Castable, id)
			}
		}
		if v.Seats = append(v.Seats, sv); s.ID == player {
			v.Shop = g.wares(s.Hero)
		}
	}
	out, err := json.Marshal(v)
	if err != nil {
		panic(err) // plain data always marshals
	}
	return out
}
