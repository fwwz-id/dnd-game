package game

import (
	"encoding/json/v2"
	"fmt"
	"slices"
	"strings"
)

// Party is the heroes who are together in one place, with their own fight, clock
// and thread of the story. While everyone is together a game has one. The world
// around them is the Game, which all parties share.
type Party struct {
	*Game   `json:"-"`
	Seats   []*Seat  `json:"seats"`
	Place   string   `json:"place"`
	Camp    *Camp    `json:"camp,omitzero"` // set while they are between two places
	Seen    []string `json:"seen"`
	At      int      `json:"at"`     // minutes since the first midnight
	Walked  int      `json:"walked"` // minutes since they last slept
	Combat  *Combat  `json:"combat"`
	Next    string   `json:"next"` // the seat to act outside fights, see Acting
	Roll    *Waiting `json:"roll"`
	Options []string `json:"options"`
	Stuck   bool     `json:"stuck"` // the last narration failed
	Busy    bool     `json:"busy"`
	Speech  string   `json:"-"` // what the narrator has said so far this turn
	Rests   struct {
		Short int `json:"short"`
		Long  int `json:"long"`
	} `json:"rests"`

	// Wait holds a roll until its player taps, and reports false when they did not in time.
	Wait   func() bool `json:"-"`
	roller *Seat       // who may tap during this action
}

// Camp is a night by the road, when a trip did not fit in one day.
type Camp struct {
	From string `json:"from"`
	To   string `json:"to"`
	Left int    `json:"left"` // minutes still to walk
	Gone int    `json:"gone"` // minutes walked already
}

const (
	morning = 8 * 60 // when a story starts
	dawn    = 6 * 60 // when heroes wake up
	dayWalk = 8 * 60 // the rules: eight hours of walking a day
	night   = 8 * 60
	ahead   = 6 * 60 // how far one party's clock may run ahead of another
	campID  = "camp"
)

var errAhead = bad("The others are hours behind. Wait for them, or let their time pass.")

// Loaded ties a saved game together again. Games saved before heroes could split up become one party.
func (g *Game) Loaded(data []byte) error {
	if g.Parties == nil {
		p := &Party{At: morning}
		if err := json.Unmarshal(data, p); err != nil {
			return err
		}
		g.Parties = []*Party{p}
	}
	for _, s := range g.Everyone() {
		s.Hero.Outfit()
		s.catchUp()
	}
	for _, p := range g.Parties {
		p.Game, p.Busy, p.Roll = g, false, nil
		if c := p.Combat; c != nil && c.Map == nil { // saved before fights had a board
			p.lay()
			if s := p.Acting(); s != nil {
				c.Turn.Steps = s.Sheet().Speed
			}
		}
	}
	return nil
}

// Everyone is every player's seat, wherever their hero is.
func (g *Game) Everyone() (all []*Seat) {
	for _, p := range g.Parties {
		all = append(all, p.Seats...)
	}
	return all
}

// Find is where a player's hero is.
func (g *Game) Find(id string) (*Party, *Seat, error) {
	for _, p := range g.Parties {
		if s, err := p.Seat(id); err == nil {
			return p, s, nil
		}
	}
	return nil, nil, bad("You are not in this game.")
}

// PlaceName is where the party is, for the list of games.
func (g *Party) PlaceName() string { return g.here().Name }

func (g *Party) names() string { return g.nameList(g.Seats) }

func (g *Game) nameList(seats []*Seat) string {
	list := make([]string, len(seats))
	for i, s := range seats {
		list[i] = s.Hero.Name
	}
	if n := len(list) - 1; n > 0 {
		return strings.Join(list[:n], ", ") + g.tr(" and ", " dan ") + list[n]
	}
	return strings.Join(list, "")
}

// log keeps what happens while heroes are apart with those who were there.
func (g *Party) log(e Entry) *Entry {
	if len(g.Parties) > 1 {
		for _, s := range g.Seats {
			e.For = append(e.For, s.ID)
		}
	}
	return g.Game.log(e)
}

func (e *Entry) seenBy(id string) bool { return e.For == nil || slices.Contains(e.For, id) }

// knows reports whether anyone in the party was there.
func (g *Party) knows(e *Entry) bool {
	return g.witnesses(e) != nil
}

func (g *Party) witnesses(e *Entry) (who []*Seat) {
	for _, s := range g.Seats {
		if e.seenBy(s.ID) {
			who = append(who, s)
		}
	}
	return who
}

// elsewhere tells the narrator about the other parties, so that all stories stay in one world.
func (g *Party) elsewhere() string {
	if len(g.Parties) < 2 {
		return ""
	}
	b := &strings.Builder{}
	b.WriteString("<elsewhere>\nThese heroes are somewhere else. The heroes here do not know what they are doing. Keep your story true to it, but never tell it.\n")
	for _, o := range g.Parties {
		if o == g {
			continue
		}
		fmt.Fprintf(b, "- %s: at %s, %s", o.names(), o.here().Name, g.clock(o.At))
		if o.Combat != nil {
			b.WriteString(", in a fight")
		}
		b.WriteString(".")
		for _, e := range slices.Backward(g.Log) {
			if e.T == "narration" && e.For != nil && o.knows(e) && !g.knows(e) {
				b.WriteString(" Last there: " + cut(e.Text, 400))
				break
			}
		}
		b.WriteString("\n")
	}
	b.WriteString("</elsewhere>\n\n")
	return b.String()
}

/* ---------- time and distance ---------- */

// clock is a time as players read it, such as "Day 1, 10.30".
func (g *Game) clock(at int) string {
	return g.tr("Day %d, %02d.%02d", "Hari %d, %02d.%02d", at/1440+1, at/60%24, at%60)
}

// walk is the minutes on foot between two neighbours, at 4.8 km an hour.
func (a *Adventure) walk(from, to string) int {
	m := a.km(from, to) * 60 * 10 / 48
	if m <= 60 {
		return max(10, (m+5)/10*10)
	}
	return (m + 15) / 30 * 30
}

// way is the minutes on foot by the shortest route.
func (a *Adventure) way(from, to string) int {
	best, queue := map[string]int{from: 0}, []string{from}
	for len(queue) > 0 {
		at := queue[0]
		queue = queue[1:]
		for _, l := range a.place(at).Links {
			if m, ok := best[l]; !ok || best[at]+a.walk(at, l) < m {
				best[l] = best[at] + a.walk(at, l)
				queue = append(queue, l)
			}
		}
	}
	return best[to]
}

// away is the minutes on foot to another party.
func (g *Party) away(o *Party) int {
	if g.Camp != nil {
		return min(g.Camp.Left+o.from(g.Camp.To), g.Camp.Gone+o.from(g.Camp.From))
	}
	return o.from(g.Place)
}

// from is the minutes a walker needs to reach this party from a place.
func (g *Party) from(place string) int {
	if c := g.Camp; c != nil {
		return min(g.Adventure.way(place, c.From)+c.Gone, g.Adventure.way(place, c.To)+c.Left)
	}
	return g.Adventure.way(place, g.Place)
}

// here is the place the party is in. A camp is a place of its own for one night.
func (g *Party) here() *Place {
	c := g.Camp
	if c == nil {
		return g.place(g.Place)
	}
	a, b := g.place(c.From), g.place(c.To)
	part := func(x, y Num) Num { return x + (y-x)*Num(c.Gone)/Num(c.Gone+c.Left) }
	return &Place{ID: campID, Name: g.tr("Camp near %s", "Kemah dekat %s", b.Name), Scene: campID, X: part(a.X, b.X), Y: part(a.Y, b.Y), Links: []string{c.To, c.From},
		Desc: fmt.Sprintf("A camp for the night beside the way from %s to %s.", a.Name, b.Name)}
}

// minutes is the walk to a neighbouring place.
func (g *Party) minutes(to string) int {
	if c := g.Camp; c != nil {
		if to == c.To {
			return c.Left
		}
		return c.Gone
	}
	return g.Adventure.walk(g.Place, to)
}

// wake is when heroes get up after lying down. Early sleepers stay until the next morning.
func wake(at int) int {
	at += night
	if h := at % 1440; h < dawn || h > 12*60 {
		at += (dawn - h + 1440) % 1440
	}
	return at
}

// sleep ends the day.
func (g *Party) sleep() {
	g.At = wake(g.At)
	g.Walked, g.Rests.Short = 0, 0
	for _, s := range g.Seats {
		if !s.Dead {
			s.restore()
			s.Inspiration = s.Inspiration || rules.Species[s.Hero.Species].Inspiration
		}
	}
}

// behind is the parties whose clocks are too far back for this one to travel or rest.
func (g *Party) behind() (slow []*Party) {
	for _, o := range g.Parties {
		if o.At < g.At-ahead {
			slow = append(slow, o)
		}
	}
	return slow
}

// catchUp lets the time of slower parties pass while they wait.
func (g *Party) catchUp() error {
	slow := g.behind()
	if slow == nil {
		return bad("Nobody is far behind.")
	}
	for _, o := range slow {
		if o.Busy || o.Combat != nil {
			return bad("They are in the middle of something. Give them a moment.")
		}
	}
	for _, o := range slow {
		if g.At-o.At >= night {
			o.sleep()
		}
		o.At = max(o.At, g.At)
		o.event("move", "Time passes for %s at %s. It is now %s.", "%s nunggu di %s. Sekarang %s.", o.names(), o.here().Name, g.clock(o.At))
	}
	return nil
}

/* ---------- splitting up and meeting again ---------- */

// split leaves some heroes behind as a party of their own.
func (g *Party) split(stay []*Seat) {
	g.Seats = slices.DeleteFunc(g.Seats, func(s *Seat) bool { return slices.Contains(stay, s) })
	g.announce("move", "%s sets off without %s.", "%s pergi tanpa %s.", g.names(), g.nameList(stay))
	o := *g
	o.Seats, o.Seen, o.Busy, o.Speech, o.Wait, o.roller = stay, slices.Clone(g.Seen), false, "", nil, nil
	g.Parties = append(g.Parties, &o)
}

// spot is where a party stands, for finding out who is together.
func (g *Party) spot() any {
	if g.Camp != nil {
		return *g.Camp
	}
	return g.Place
}

// meet joins every party in the same place that is not in the middle of its own turn.
func (g *Party) meet() {
	for _, o := range slices.Clone(g.Parties) {
		if o == g || o.Busy || o.spot() != g.spot() || (o.Combat != nil && g.Combat != nil) {
			continue
		}
		late := g.Seats
		if g.Combat != nil {
			late = o.Seats
		} else {
			g.Combat = o.Combat
		}
		if c := g.Combat; c != nil {
			for _, s := range late {
				c.Order = append(c.Order, Order{ID: s.ID, Hero: true}) // they act at the end of the round
			}
		}
		g.Seats, g.Seen = append(g.Seats, o.Seats...), union(g.Seen, o.Seen)
		for _, s := range late {
			if g.Combat != nil {
				g.enter(s.ID, true)
			}
		}
		g.At, g.Walked = max(g.At, o.At), max(g.Walked, o.Walked)
		g.Rests.Short, g.Rests.Long = max(g.Rests.Short, o.Rests.Short), max(g.Rests.Long, o.Rests.Long)
		g.Stuck = g.Stuck || o.Stuck
		g.Parties = slices.DeleteFunc(g.Parties, func(p *Party) bool { return p == o })
		g.event("good", "%s are together again at %s.", "%s ketemu lagi di %s.", g.names(), g.here().Name)
	}
}

// Finish ends a party's turn, and lets friends who arrived meanwhile join.
func (g *Party) Finish() {
	g.Busy, g.Speech = false, ""
	g.meet()
}

// travel moves heroes to a neighbouring place and reports whether it is new to them. Heroes in stay are left behind.
// A trip that does not fit in the day ends in a camp on the way.
func (g *Party) travel(id string, stay []*Seat) (first bool, err error) {
	switch {
	case g.Combat != nil:
		return false, bad("You cannot leave in the middle of a fight.")
	case !slices.Contains(g.reachable(), id):
		return false, bad("You cannot get there directly from here. Reachable: %s", strings.Join(g.reachable(), ", "))
	case g.behind() != nil:
		return false, errAhead
	case g.Walked >= dayWalk:
		return false, bad("You have walked all day. Sleep first.")
	}
	// Someone who is out of the adventure cannot play on alone.
	if slices.ContainsFunc(stay, func(s *Seat) bool { return !s.Dead }) {
		g.split(stay)
	}
	who := g.tr("The party", "Kalian")
	if len(g.Parties) > 1 {
		who = g.names()
	}
	trip := g.minutes(id)
	today := min(trip, dayWalk-g.Walked)
	g.At, g.Walked = g.At+today, g.Walked+today
	if today < trip {
		c := Camp{From: g.Place, To: id}
		if g.Camp != nil {
			c = *g.Camp
			if id == c.From {
				c = Camp{From: c.To, To: c.From, Gone: c.Left}
			}
		}
		c.Gone, c.Left = c.Gone+today, trip-today
		g.Camp = &c
		g.event("move", "%s walked until dark and made camp on the way to %s.", "%s udah jalan 8 jam hari ini, jadi berkemah dulu di jalan ke %s.", who, g.place(id).Name)
	} else {
		first = !slices.Contains(g.Seen, id)
		g.Place, g.Camp, g.Seen = id, nil, union(g.Seen, []string{id})
		g.event("move", "%s travels to %s.", "%s pergi ke %s.", who, g.here().Name)
	}
	g.meet()
	return first, nil
}
