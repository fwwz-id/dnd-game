package game

import (
	"cmp"
	_ "embed"
	"math"
	"math/rand/v2"
	"slices"
	"strings"
)

// The board: where everyone stands in a fight, how far they can walk, and what
// they can see and hit. A square is 5 feet and is written as y*cols + x.
//
// On a map, a capital letter or # is solid and a small letter is slow going.

const cols, rows = 8, 10

const (
	low   = "ABFG" // solid things to see over, such as a table. They give half cover.
	water = 'O'    // solid, but nothing to hide behind
)

// One layout for every kind of place, several side by side under a line with their names.
//
//go:embed maps.txt
var mapsText string

var boards = readBoards()

func readBoards() map[string][]string {
	all := map[string][]string{}
	var names []string
	for line := range strings.Lines(mapsText) {
		parts := strings.Fields(line)
		if len(parts) > 0 && len(parts[0]) == cols && len(all[names[0]]) < rows {
			for i, row := range parts {
				all[names[i]] = append(all[names[i]], row)
			}
		} else if len(parts) > 0 {
			names = parts
			for _, n := range names {
				all[n] = nil
			}
		}
	}
	return all
}

func (c *Combat) tile(sq int) byte { return c.Map[sq/cols][sq%cols] }

func solid(tile byte) bool { return tile == '#' || tile >= 'A' && tile <= 'Z' }

// tall things block the view.
func tall(tile byte) bool {
	return solid(tile) && tile != water && strings.IndexByte(low, tile) < 0
}

func apart(a, b int) int {
	return max(max(a%cols-b%cols, b%cols-a%cols), max(a/cols-b/cols, b/cols-a/cols))
}

// beyond is the neighbour of a square, if it is on the board.
func beyond(sq, dx, dy int) (int, bool) {
	x, y := sq%cols+dx, sq/cols+dy
	return y*cols + x, x >= 0 && x < cols && y >= 0 && y < rows
}

var around = [8][2]int{{0, -1}, {1, -1}, {1, 0}, {1, 1}, {0, 1}, {-1, 1}, {-1, 0}, {-1, -1}}

/* ---------- who stands where ---------- */

// body is anyone who takes up a square.
type body struct {
	id    string
	hero  bool
	at    int
	able  bool // can act and react
	reach int
	out   Effects
}

func (g *Party) bodies() (all []body) {
	at := g.Combat.Spots
	for _, s := range g.Seats {
		if sq, ok := at[s.ID]; ok && !s.Dead {
			all = append(all, body{s.ID, true, sq, s.HP > 0 && !s.Effects.has(idle...), 1, s.Effects})
		}
	}
	for _, f := range g.Combat.living() {
		if f.Effects.has("banished") {
			continue
		}
		all = append(all, body{f.ID, false, at[f.ID], !f.Effects.has(idle...), f.monster().Attack.Range, f.Effects})
	}
	return all
}

// open reports whether someone can stand on a square.
func (g *Party) open(sq int) bool {
	return !solid(g.Combat.tile(sq)) && !slices.ContainsFunc(g.bodies(), func(b body) bool { return b.at == sq })
}

// put gives someone the open square nearest to the one they would like.
func (g *Party) put(id string, want int) {
	delete(g.Combat.Spots, id)
	best, far := want, 99
	for sq := range cols * rows {
		if n := apart(want, sq); n < far && g.open(sq) {
			best, far = sq, n
		}
	}
	g.Combat.Spots[id] = best
}

// enter puts a hero at the bottom of the board, or a foe at the top.
func (g *Party) enter(id string, hero bool) {
	x, y := rand.IntN(cols), 1+rand.IntN(3)
	if hero {
		x, y = 2+rand.IntN(4), 7+rand.IntN(3)
	}
	g.put(id, y*cols+x)
}

// lay sets out the board for a fight and puts everyone on it.
func (g *Party) lay() {
	c := g.Combat
	if c.Scene = g.here().Scene; boards[c.Scene] == nil {
		c.Scene = cmp.Or(map[string]string{"crypt": "graveyard", "coast": "harbour", "mountain": "pass"}[g.Adventure.Theme], "forest")
	}
	c.Map, c.Spots = boards[c.Scene], map[string]int{}
	for _, f := range c.Foes {
		g.enter(f.ID, false)
	}
	for _, s := range g.Seats {
		g.enter(s.ID, true)
	}
}

// beside reports whether another hero who can act stands next to a square.
func (g *Party) beside(sq int, but *Seat) bool {
	return slices.ContainsFunc(g.bodies(), func(b body) bool { return b.hero && b.able && b.id != but.ID && apart(sq, b.at) == 1 })
}

// nextTo names the heroes beside a foe, for the narrator.
func (g *Party) nextTo(f *Foe) string {
	var who []*Seat
	for _, s := range g.standing() {
		if f.alive() && apart(g.Combat.Spots[f.ID], g.Combat.Spots[s.ID]) <= 1 {
			who = append(who, s)
		}
	}
	return g.nameList(who)
}

// touches reports whether a hero can help a friend from where they stand. Outside fights they always can.
func (g *Party) touches(s, x *Seat, squares int) error {
	if g.Combat != nil && apart(g.Combat.Spots[s.ID], g.Combat.Spots[x.ID]) > squares {
		return bad("That friend is too far away. Move closer first.")
	}
	return nil
}

/* ---------- walking ---------- */

type way struct {
	cost int
	from int // the square before
	rank int // cost first, then fewer free attacks, then a straighter line
}

// thorny reports whether a square is full of thorns.
func (c *Combat) thorny(sq int) bool {
	for _, cells := range c.Spikes {
		if slices.Contains(cells, sq) {
			return true
		}
	}
	return false
}

// prick hurts whoever comes onto a square full of thorns.
func (g *Party) prick(id string) {
	if !g.Combat.thorny(g.Combat.Spots[id]) || slices.ContainsFunc(g.bodies(), func(b body) bool { return b.id == id && b.out.has("flying") }) {
		return
	}
	dmg := roll("2d4", false)
	if s, err := g.Seat(id); err == nil {
		g.event("bad", "Thorns cut %s for %d damage.", "%s ketusuk duri, %d damage.", s.Hero.Name, g.hurtHero(s, dmg, "piercing", g.tr("the thorns", "duri")))
		return
	}
	f := g.Combat.Foes[slices.IndexFunc(g.Combat.Foes, func(f *Foe) bool { return f.ID == id })]
	g.event("", "Thorns cut %s for %d damage.", "%s ketusuk duri, %d damage.", f.Name, dmg)
	g.hurtFoe(f, dmg, "piercing")
}

// foesOf is who could hit someone that walks away from them.
func (g *Party) foesOf(hero bool) (all []body) {
	for _, b := range g.bodies() {
		if b.hero != hero && b.able && !b.out.has("addled", "sluggish", "confused", "dominated") && !slices.Contains(g.Combat.Reacted, b.id) {
			all = append(all, b)
		}
	}
	return all
}

// ways finds the cheapest way to every square within some steps. A way may cross a friend's square.
func (g *Party) ways(id string, steps int, free bool) map[int]way {
	c, all := g.Combat, g.bodies()
	me := all[slices.IndexFunc(all, func(b body) bool { return b.id == id })]
	toll := map[int]int{} // what it costs to cross someone, or 0 for nobody
	for _, b := range all {
		if b.hero != me.hero {
			toll[b.at] = 99
			if !b.able {
				toll[b.at] = 2
			}
		}
	}
	var watch []body
	if !free && !me.out.has("hidden", "invisible", "unseen") {
		watch = g.foesOf(me.hero)
	}
	found := map[int]way{me.at: {}}
	for todo := []int{me.at}; len(todo) > 0; {
		i := 0
		for j := range todo {
			if found[todo[j]].rank < found[todo[i]].rank {
				i = j
			}
		}
		at := todo[i]
		todo = slices.Delete(todo, i, i+1)
		for _, dir := range around {
			sq, ok := beyond(at, dir[0], dir[1])
			if !ok || solid(c.tile(sq)) {
				continue
			}
			w := way{cost: max(1, toll[sq]), from: at}
			if t := c.tile(sq); t >= 'a' && t <= 'z' && !me.out.has("flying") {
				w.cost = max(2, w.cost)
			}
			if c.thorny(sq) {
				w.cost = max(2, w.cost)
				w.rank += 60
			}
			if dir[0] != 0 && dir[1] != 0 {
				if solid(c.tile(at+dir[0])) || solid(c.tile(at+dir[1]*cols)) {
					continue // no squeezing past a corner
				}
				w.rank++
			}
			for _, b := range watch {
				if apart(b.at, at) <= b.reach && apart(b.at, sq) > b.reach {
					w.rank += 100
				}
			}
			w.rank += found[at].rank + w.cost*10000
			w.cost += found[at].cost
			if old, seen := found[sq]; w.cost <= steps && (!seen || w.rank < old.rank) {
				found[sq] = w
				todo = append(todo, sq)
			}
		}
	}
	return found
}

// route is the squares on the way, from the first step to the goal.
func route(ways map[int]way, to int) (path []int) {
	for at := to; ways[at].cost > 0; at = ways[at].from {
		path = append(path, at)
	}
	slices.Reverse(path)
	return path
}

// leaving is who gets a free attack on someone taking a route.
func (g *Party) leaving(hero bool, from int, path []int) (ids []string) {
	for _, b := range g.foesOf(hero) {
		at := from
		for _, sq := range path {
			if apart(b.at, at) <= b.reach && apart(b.at, sq) > b.reach {
				ids = append(ids, b.id)
				break
			}
			at = sq
		}
	}
	return ids
}

// walk moves someone step by step and returns the steps it took. Whoever they
// walk away from may hit them once, which can stop them.
func (g *Party) walk(id string, ways map[int]way, to int, free bool, up func() bool) int {
	c, hero := g.Combat, slices.ContainsFunc(g.Seats, func(s *Seat) bool { return s.ID == id })
	for _, sq := range route(ways, to) {
		if !free {
			for _, by := range g.leaving(hero, c.Spots[id], []int{sq}) {
				c.Reacted = append(c.Reacted, by)
				g.freeAttack(by, id)
				if !up() {
					cost := ways[c.Spots[id]].cost
					g.put(id, c.Spots[id]) // maybe a friend stands here
					return cost
				}
			}
		}
		c.Spots[id] = sq
		if g.prick(id); !up() {
			g.put(id, sq)
			return ways[sq].cost
		}
	}
	return ways[to].cost
}

func (g *Party) freeAttack(by, on string) {
	i := slices.IndexFunc(g.Combat.Foes, func(f *Foe) bool { return f.ID == by || f.ID == on })
	f := g.Combat.Foes[i]
	if s, err := g.Seat(on); err == nil {
		g.event("fight", "%s walks away, so %s gets a free attack.", "%s pergi, jadi %s dapet satu serangan gratis.", s.Hero.Name, f.Name)
		if s.Hero.has("escape") {
			f.Effects.add(Effect{ID: "sapped"})
		}
		g.foeStrike(f, s, f.monster().Attack)
	} else if s, err := g.Seat(by); err == nil {
		g.event("fight", "%s walks away, so %s gets a free attack.", "%s pergi, jadi %s dapet satu serangan gratis.", f.Name, s.Hero.Name)
		g.strike(s, f, s.Sheet().melee())
	}
}

// move walks the acting hero to a square.
func (g *Party) move(s *Seat, to int) error {
	t := g.Combat.Turn
	free := t.Free || s.Effects.has("hidden", "invisible", "unseen")
	ways := g.ways(s.ID, g.steps(s), free)
	if w, ok := ways[to]; !ok || w.cost == 0 || !g.open(to) {
		return bad("You cannot get to that square now.")
	}
	t.Walked = true
	g.rise(s)
	t.Steps -= g.walk(s.ID, ways, to, free, func() bool { return s.HP > 0 && !s.Effects.has("prone", "grappled") })
	g.guard(s)
	return nil
}

/* ---------- seeing ---------- */

type point struct{ x, y float64 }

func middle(sq int) point { return point{float64(sq%cols) + .5, float64(sq/cols) + .5} }

// corners are just inside a square, so that nobody looks along the face of the pillar they stand behind.
func corners(sq int) [4]point {
	x, y := float64(sq%cols), float64(sq/cols)
	return [4]point{{x + .1, y + .1}, {x + .9, y + .1}, {x + .1, y + .9}, {x + .9, y + .9}}
}

// crosses reports whether the line between two points runs through a square, not just along its edge.
func crosses(a, b point, sq int) bool {
	in, out := 0.0, 1.0
	for _, s := range [2][3]float64{{a.x, b.x - a.x, float64(sq % cols)}, {a.y, b.y - a.y, float64(sq / cols)}} {
		if s[1] == 0 {
			if s[0] <= s[2] || s[0] >= s[2]+1 {
				return false
			}
			continue
		}
		p, q := (s[2]-s[0])/s[1], (s[2]+1-s[0])/s[1]
		in, out = max(in, min(p, q)), min(out, max(p, q))
	}
	return out-in > 1e-9
}

// between reports whether a line crosses a square that matches.
func between(a, b point, match func(sq int) bool) bool {
	for y := int(min(a.y, b.y)); y <= min(rows-1, int(max(a.y, b.y))); y++ {
		for x := int(min(a.x, b.x)); x <= min(cols-1, int(max(a.x, b.x))); x++ {
			if sq := y*cols + x; match(sq) && crosses(a, b, sq) {
				return true
			}
		}
	}
	return false
}

func (c *Combat) wall(sq int) bool { return tall(c.tile(sq)) }

// sight is the cover that a target has from an attacker: 0, 2 or 5 on its armour class.
// The rules compare the lines from the attacker's best corner to the four corners of the target.
func (g *Party) sight(from, to int) (cover int, ok bool) {
	c := g.Combat
	if apart(from, to) <= 1 {
		return 0, true
	}
	blocked := 4
	for _, a := range corners(from) {
		n := 0
		for _, b := range corners(to) {
			if between(a, b, c.wall) {
				n++
			}
		}
		blocked = min(blocked, n)
	}
	if blocked == 4 {
		return 0, false
	}
	cover = [4]int{0, 2, 2, 5}[blocked]
	if cover == 0 {
		busy := map[int]bool{}
		for _, b := range g.bodies() {
			busy[b.at] = b.at != from && b.at != to
		}
		if between(middle(from), middle(to), func(sq int) bool { return busy[sq] || strings.IndexByte(low, c.tile(sq)) >= 0 }) {
			cover = 2
		}
	}
	return cover, true
}

// unseen reports whether a hero has something to hide behind.
func (g *Party) unseen(s *Seat) bool {
	for _, b := range g.bodies() {
		if !b.hero && b.able {
			if cover, ok := g.sight(b.at, g.Combat.Spots[s.ID]); ok && cover < 5 {
				return false
			}
		}
	}
	return true
}

/* ---------- aiming ---------- */

// Aim is how an attack on a foe looks from where the hero stands.
type Aim struct {
	Need  int `json:"need,omitzero"` // the lowest roll that hits
	Adv   int `json:"adv,omitzero"`
	Cover int `json:"cover,omitzero"`
}

func (g *Party) aim(s *Seat, f *Foe, a Attack) (Aim, error) {
	from, to := g.Combat.Spots[s.ID], g.Combat.Spots[f.ID]
	n := apart(from, to)
	if f.Effects.has("banished") {
		return Aim{}, bad("That foe is not in this world now.")
	}
	if a.metal && !f.monster().Metal {
		return Aim{}, bad("That foe has no metal on it.")
	}
	if n > a.Long {
		return Aim{}, bad("That foe is out of reach.")
	}
	cover, ok := g.sight(from, to)
	if !ok {
		return Aim{}, bad("You cannot see that foe from here.")
	}
	near, shot, has := n <= 1, a.Range > 1 && (a.Ranged || n > max(1, a.reach)), f.Effects.has
	mine := func(id string) bool {
		return slices.ContainsFunc(f.Effects, func(e Effect) bool { return e.ID == id && e.Src == s.ID })
	}
	if slices.ContainsFunc(f.Effects, func(e Effect) bool { return e.ID == "sundered" && e.Src != s.ID }) {
		cover -= 5
	}
	plus := has(helpless...) || s.Effects.has("foresight") || mine("marked") && s.Hero.is("ranger", 17) || has("dancing", "outlined", "restrained", "exposed", "blinded") || mine("vexed") ||
		(a.pack && g.beside(to, s)) || (has("prone") && near) || f.helped(s) ||
		s.Effects.has("hidden", "steady", "invisible", "unseen") || (s.Effects.has("reckless") && a.Ability == "str") || (a.spell && s.Effects.has("sorcery")) || (f.held(s) && s.Hero.grappler())
	minus := a.unwieldy || s.Effects.has("poisoned", "scared", "restrained", "prone") || (s.Effects.has("grappled") && !s.heldBy(f)) || (has("prone") && !near) || n > a.Range || (shot && g.pressed(true, from))
	out := Aim{Need: clamp(f.ac()+cover-a.Hit, 2, 20), Cover: cover}
	if plus && !minus {
		out.Adv = 1
	} else if minus && !plus {
		out.Adv = -1
	}
	return out, nil
}

// ac is how hard a foe is to hit.
func (f *Foe) ac() int {
	if f.Effects.has("sluggish") {
		return f.monster().AC - 2
	}
	return f.monster().AC
}

// helped reports whether a friend of the hero is distracting this foe.
func (f *Foe) helped(s *Seat) bool {
	return slices.ContainsFunc(f.Effects, func(e Effect) bool { return e.ID == "helped" && e.Src != s.ID })
}

// pressed reports whether an able enemy stands next to someone who wants to shoot.
func (g *Party) pressed(hero bool, sq int) bool {
	return slices.ContainsFunc(g.bodies(), func(b body) bool { return b.hero != hero && b.able && apart(b.at, sq) <= 1 })
}

// target checks the foe that a player chose, or finds the first one the hero can hit.
func (g *Party) target(s *Seat, id string, a Attack) (*Foe, error) {
	if g.Combat == nil {
		return nil, bad("There is no foe to target.")
	}
	var first *Foe
	for _, f := range g.Combat.living() {
		_, err := g.aim(s, f, a)
		if f.ID == id {
			return f, err
		}
		if first == nil && err == nil {
			first = f
		}
	}
	if first == nil {
		return nil, bad("No foe is in reach. Move closer first.")
	}
	return first, nil
}

// nearest is the chosen foe when it is in reach, or else the first one that is.
func (g *Party) nearest(s *Seat, id string, a Attack) (*Foe, error) {
	if f, err := g.target(s, id, a); err == nil {
		return f, nil
	}
	return g.target(s, "", a)
}

// push moves a foe straight away from a square, as far as there is room.
func (g *Party) push(f *Foe, from, squares int) {
	at := g.Combat.Spots
	dx, dy := cmp.Compare(at[f.ID]%cols, from%cols), cmp.Compare(at[f.ID]/cols, from/cols)
	was := at[f.ID]
	for range squares {
		sq, ok := beyond(at[f.ID], dx, dy)
		if !ok || !g.open(sq) {
			break
		}
		at[f.ID] = sq
		if g.prick(f.ID); !f.alive() {
			return
		}
	}
	if at[f.ID] != was {
		g.event("", "%s is pushed back.", "%s kedorong mundur.", f.Name)
	}
}

// drag pulls a hero straight toward a square.
func (g *Party) drag(s *Seat, to, squares int) {
	at := g.Combat.Spots
	was := at[s.ID]
	for range squares {
		sq, ok := beyond(at[s.ID], cmp.Compare(to%cols, at[s.ID]%cols), cmp.Compare(to/cols, at[s.ID]/cols))
		if !ok || !g.open(sq) || s.HP <= 0 {
			break
		}
		at[s.ID] = sq
		g.prick(s.ID)
	}
	if at[s.ID] != was {
		g.event("", "%s is pulled closer.", "%s ketarik mendekat.", s.Hero.Name)
	}
}

/* ---------- areas ---------- */

// Area is one way to aim a spell that fills several squares. At is a direction
// (see around) for what starts at the hero, or else a crossing of grid lines.
type Area struct {
	At    int      `json:"at"`
	Cells []int    `json:"cells"`
	Hits  []string `json:"hits"`
	score int
}

// cells is the squares that a shape covers and that its origin can see.
func (c *Combat) cells(shape string, size, from, at int) (out []int) {
	long := cmp.Or(size, 3) // of a cone
	eye, spot := middle(from), point{float64(at % (cols + 1)), float64(at / (cols + 1))}
	for sq := range cols * rows {
		p, in := middle(sq), false
		switch shape {
		case "cone", "wave":
			dx, dy := around[at][0], around[at][1]
			x, y := sq%cols-from%cols, sq/cols-from/cols
			ahead, side := x*dx+y*dy, max(x*dy-y*dx, y*dx-x*dy)
			switch {
			case shape == "wave": // a cube of three squares beside the hero
				in = max(x-2*dx, 2*dx-x) <= 1 && max(y-2*dy, 2*dy-y) <= 1
			case dx == 0 || dy == 0:
				in = ahead >= 1 && ahead <= long && side <= min(long/2, ahead-1)
			default:
				in = x*dx >= 1 && y*dy >= 1 && ahead <= long*4/3
			}
		case "line": // two squares wide
			x, y := sq%cols-from%cols, sq/cols-from/cols
			dx, dy := around[at][0], around[at][1]
			ahead, aside := x*dx+y*dy, x*dy-y*dx
			if dx != 0 && dy != 0 {
				in = x*dx >= 0 && y*dy >= 0 && ahead > 0 && (aside == 0 || aside == 1)
			} else {
				in = ahead > 0 && (aside == 0 || aside == 1)
			}
			in = in && apart(sq, from) <= size
		case "ball":
			eye = spot
			in = math.Hypot(p.x-spot.x, p.y-spot.y) <= float64(size)
		case "cube":
			eye = spot
			in = max(math.Abs(p.x-spot.x), math.Abs(p.y-spot.y)) <= float64(size)/2
		}
		if in && !solid(c.tile(sq)) && !between(eye, p, c.wall) {
			out = append(out, sq)
		}
	}
	return out
}

// areas lists the good ways to aim a shape, best first: many foes, few friends.
func (g *Party) areas(from int, hero bool, shape string, size int) (all []Area) {
	if shape == "step" {
		return g.landings(from, size)
	}
	c, n, bodies := g.Combat, len(around), g.bodies()
	aimed := shape == "ball" || shape == "cube"
	if aimed {
		n = (cols + 1) * (rows + 1)
	}
	for at := range n {
		if spot := (point{float64(at % (cols + 1)), float64(at / (cols + 1))}); aimed && between(middle(from), spot, c.wall) {
			continue
		}
		a := Area{At: at, Cells: c.cells(shape, size, from, at)}
		foes := 0
		for _, b := range bodies {
			if slices.Contains(a.Cells, b.at) {
				a.Hits = append(a.Hits, b.id)
				if a.score -= 11; b.hero != hero && (b.able || hero) {
					a.score += 21
					foes++
				}
			}
		}
		if foes > 0 && !slices.ContainsFunc(all, func(o Area) bool { return slices.Equal(o.Hits, a.Hits) }) {
			all = append(all, a)
		}
	}
	slices.SortStableFunc(all, func(a, b Area) int { return b.score - a.score })
	return all[:min(8, len(all))]
}

// landings are the free squares that a hero can see within some squares, the ones far from foes first.
func (g *Party) landings(from, size int) (all []Area) {
	for sq := range cols * rows {
		if _, seen := g.sight(from, sq); !seen || sq == from || apart(from, sq) > size || !g.open(sq) {
			continue
		}
		a := Area{At: sq, Cells: []int{sq}, score: 99}
		for _, f := range g.Combat.living() {
			a.score = min(a.score, apart(sq, g.Combat.Spots[f.ID]))
		}
		all = append(all, a)
	}
	slices.SortStableFunc(all, func(a, b Area) int { return b.score - a.score })
	return all
}

// area is the squares a player chose, or the best ones.
func (g *Party) area(s *Seat, shape string, size int, at *int) (Area, error) {
	list := g.areas(g.Combat.Spots[s.ID], true, shape, size)
	if len(list) == 0 {
		return Area{}, bad("No foe is in reach. Move closer first.")
	}
	if at != nil {
		if i := slices.IndexFunc(list, func(a Area) bool { return a.At == *at }); i >= 0 {
			return list[i], nil
		}
		return Area{}, bad("You cannot aim there.")
	}
	return list[0], nil
}

func (a *Area) hits(id string) bool { return slices.Contains(a.Hits, id) }

/* ---------- foes ---------- */

// plan is what a foe does next: where it goes, whom it attacks and with what.
type plan struct {
	to    int
	who   *Seat
	blow  Blow
	score int
}

// betray makes a foe attack the nearest of its own friends. It reports false when none is in reach.
func (g *Party) betray(f *Foe, steps int) bool {
	at, b := g.Combat.Spots, f.monster().Attack
	ways := g.ways(f.ID, steps, true)
	var x *Foe
	to, cost := at[f.ID], 999
	for _, o := range g.Combat.living() {
		if o == f || o.Effects.has("banished") {
			continue
		}
		for sq, w := range ways {
			if apart(sq, at[o.ID]) <= b.Range && w.cost < cost && (sq == at[f.ID] || g.open(sq)) {
				x, to, cost = o, sq, w.cost
			}
		}
	}
	if x == nil {
		return false
	}
	if g.walk(f.ID, ways, to, true, f.alive); !f.alive() {
		return true
	}
	if r := d20(b.Hit, false, false, false); r.Pick != 20 && r.Total < x.ac() {
		g.event("good", "%s attacks its friend %s and misses.", "%s nyerang temannya sendiri, %s, tapi meleset.", f.Name, x.Name)
	} else {
		dmg := roll(b.Dmg, r.Pick == 20)
		g.event("good", "%s attacks its friend %s for %d damage.", "%s nyerang temannya sendiri, %s, %d damage.", f.Name, x.Name, dmg)
		g.hurtFoe(x, dmg, b.Type)
	}
	return true
}

// prey is who a foe can go after: the standing heroes who are in this world.
func (g *Party) prey() []*Seat {
	return slices.DeleteFunc(g.standing(), func(s *Seat) bool { return s.Effects.has("away") })
}

// think finds the best square to attack from. A foe with nobody in reach gets no target.
func (g *Party) think(f *Foe, ways map[int]way) (best plan) {
	c, m, here := g.Combat, f.monster(), g.Combat.Spots[f.ID]
	up := g.prey()
	rand.Shuffle(len(up), func(i, j int) { up[i], up[j] = up[j], up[i] })
	best = plan{to: here, score: -1000}
	for sq, w := range ways {
		if sq != here && !g.open(sq) {
			continue
		}
		closest := 99
		for _, s := range up {
			closest = min(closest, apart(sq, c.Spots[s.ID]))
		}
		for _, s := range up {
			n := apart(sq, c.Spots[s.ID])
			p := plan{to: sq, who: s, blow: m.Attack, score: 100 - 2*w.cost - w.rank%10000/4} // a free attack counts for 25
			switch {
			case n <= m.Attack.Range && !(f.Far && w.cost > 0) && !(s.Effects.has("antilife") && m.Kind != "undead" && m.Kind != "armor"):
				if f.Far {
					p.score -= 60 // it would rather keep its distance
				}
			case m.Shot != nil && n <= m.Shot.Long && closest > 1:
				p.blow = *m.Shot
				if p.score -= 50; f.Far {
					p.score += 3*min(closest, 6) + 30
				}
				if n > m.Shot.Range {
					p.score -= 20
				}
			default:
				continue
			}
			if s.Effects.has("hidden", "invisible", "unseen") {
				p.score -= 30
			}
			if s.heldBy(f) {
				p.score += 40
			}
			if p.score < best.score || p.score == best.score && sq > best.to {
				continue
			}
			cover, ok := g.sight(sq, c.Spots[s.ID])
			if p.score -= 3 * cover; ok && p.score > best.score {
				best = p
			}
		}
	}
	return best
}

// chase is the square on the way to the nearest hero that a foe can reach by running.
func (g *Party) chase(f *Foe, steps int) (map[int]way, int) {
	here := g.Combat.Spots[f.ID]
	ways := g.ways(f.ID, 99, f.monster().Nimble)
	goal, cost := here, 999
	for sq, w := range ways {
		for _, s := range g.prey() {
			if n := w.cost + 10*apart(sq, g.Combat.Spots[s.ID]); n < cost && (sq == here || g.open(sq)) {
				goal, cost = sq, n
			}
		}
	}
	for goal != here && (ways[goal].cost > steps || !g.open(goal)) {
		goal = ways[goal].from
	}
	return ways, goal
}

// shake ends what a foe gets over at the end of its turn.
func (g *Party) shake(f *Foe) {
	gone := f.Effects.has("banished")
	defer func() {
		if gone && !f.Effects.has("banished") {
			g.put(f.ID, g.Combat.Spots[f.ID])
			g.event("", "%s is back in this world.", "%s balik ke dunia ini.", f.Name)
		}
	}()
	if x := f.Effects.find("restrained"); x != nil && x.Spell == "flesh-to-stone" && !f.save("con", x.DC) {
		if x.N++; x.N >= 3 {
			x.ID = "petrified"
			g.event("good", "%s turns to stone.", "%s berubah jadi batu.", f.Name)
		}
	}
	f.Effects = slices.DeleteFunc(f.Effects, func(e Effect) bool {
		sp, out := rules.Spells[e.Spell], slices.Contains(helpless, e.ID)
		switch {
		case e.ID == "grappled":
			return f.save(f.wriggle(), e.DC)
		case e.Spell == "flesh-to-stone":
			return false
		case e.Save != "":
			return f.save(e.Save, e.DC)
		}
		return e.Once && (out || e.ID == "blinded") || (sp.Shake || out) && f.save(cmp.Or(sp.Save, "wis"), cmp.Or(e.DC, 10))
	})
}

func (g *Party) foeTurn(f *Foe) {
	m, solo, at := f.monster(), len(g.Seats) == 1, g.Combat.Spots
	g.Combat.Reacted = slices.DeleteFunc(g.Combat.Reacted, func(id string) bool { return id == f.ID })
	f.Effects.drop("addled")
	f.run = 0
	for _, s := range g.Seats {
		s.free(f, "poisoned", "braced")
	}
	for _, e := range slices.Clone(f.Effects) {
		if sp := rules.Spells[e.Spell]; sp.Tick != "" {
			dmg := roll(sp.more(sp.Tick, e.N), false)
			g.event("", "%s still hurts %s for %d damage.", "%s masih nyakitin %s, %d damage.", sp.Name, f.Name, dmg)
			if g.hurtFoe(f, dmg, sp.Type); !f.alive() {
				return
			}
		}
	}
	f.Effects = slices.DeleteFunc(f.Effects, func(e Effect) bool { // a grip ends when the hero falls or is out of reach
		s, err := g.Seat(e.Src)
		return e.ID == "grappled" && (err != nil || s.HP <= 0 || s.Effects.has(helpless...) || apart(at[s.ID], at[f.ID]) > 1)
	})
	defer g.shake(f)
	if m.Regen > 0 && !f.Effects.has("scorched") && f.HP < f.Max && !solo {
		f.HP = min(f.Max, f.HP+m.Regen)
		g.event("", "The wounds of %s close again. Fire or acid would stop that.", "Luka %s nutup lagi. Api atau asam bisa ngehentiin itu.", f.Name)
	}
	f.Effects.drop("scorched")
	if g.linger(f) || !f.alive() {
		return
	}
	if x := f.Effects.find("banished"); x != nil {
		if s, err := g.Seat(x.Src); err == nil && d(4) == 1 && !slices.ContainsFunc(g.Combat.living(), func(o *Foe) bool { return !o.Effects.has("banished") }) { // nobody else is left, so the fight must go on
			g.endConc(s)
			g.event("", "%s is back in this world.", "%s balik ke dunia ini.", f.Name)
		} else {
			g.event("", "%s cannot act.", "%s nggak bisa ngapa-ngapain.", f.Name)
		}
		return
	}
	if how := d(10); f.Effects.has("dominated") || f.Effects.has("confused") && how <= 8 {
		steps := m.Speed / 5
		if !f.Effects.has("dominated") {
			steps = 0
		}
		if how <= 6 && steps == 0 || !g.betray(f, steps) {
			g.event("", "%s stumbles about and does nothing.", "%s linglung dan nggak ngapa-ngapain.", f.Name)
		}
		return
	}
	if f.Effects.has("turned", "afraid") {
		g.event("", "%s backs away in fear.", "%s mundur ketakutan.", f.Name)
		ways, to, far := g.ways(f.ID, m.Speed/5, m.Nimble), at[f.ID], -1
		for sq := range cols * rows {
			if _, ok := ways[sq]; !ok || sq != at[f.ID] && !g.open(sq) {
				continue
			}
			n := 99
			for _, s := range g.prey() {
				n = min(n, apart(sq, at[s.ID]))
			}
			if n > far {
				to, far = sq, n
			}
		}
		g.walk(f.ID, ways, to, true, f.alive) // a hit would end the fear, so nobody strikes after them
		return
	}
	if f.Effects.has("laughing", "dazzled") || f.Effects.has(helpless...) {
		g.event("", "%s cannot act.", "%s nggak bisa ngapa-ngapain.", f.Name)
		return
	}
	for _, s := range g.prey() {
		if cover, ok := g.sight(at[f.ID], at[s.ID]); ok && cover < 5 && s.Effects.has("hidden") {
			s.Effects.drop("hidden")
			g.event("", "%s spots %s.", "%s ngeliat %s.", f.Name, s.Hero.Name)
		}
	}
	steps := m.Speed / 5
	if f.Effects.has("restrained", "grappled") || slices.ContainsFunc(g.Seats, func(s *Seat) bool { return s.heldBy(f) }) {
		steps = 0
	} else if f.Effects.has("prone") {
		f.Effects.drop("prone") // getting up takes half of its steps
		steps /= 2
	}
	if f.Effects.has("slowed") {
		steps = max(0, steps-2)
	}
	if f.Effects.has("sluggish") {
		steps /= 2
	}
	if f.Effects.has("cowed", "scared", "dancing", "dazed") { // it cannot come closer
		steps = 0
	}
	defer func() {
		f.Effects.drop("prone", "poisoned", "slowed", "dazed")
		if i := slices.IndexFunc(f.Effects, func(e Effect) bool { return e.ID == "restrained" && e.Spell != "flesh-to-stone" }); i >= 0 && f.save("str", cmp.Or(f.Effects[i].DC, 10)) {
			f.Effects.drop("restrained")
		}
	}()
	go_ := func(ways map[int]way, to int) bool {
		from := at[f.ID]
		steps -= g.walk(f.ID, ways, to, m.Nimble, f.alive)
		f.run = apart(from, at[f.ID])
		return f.alive()
	}
	if m.Extra != nil {
		defer g.extra(f)
	}
	if m.Breath != nil {
		f.Breath = f.Breath || d(6) >= m.Breath.Ready
		if f.Breath && g.breathe(f, g.ways(f.ID, steps, m.Nimble), go_) {
			return
		}
	}
	count := m.Count
	if solo || f.Effects.has("sluggish", "cowed", "dazed") {
		count = 1
	}
	if m.Trick != nil {
		f.Breath = f.Breath || m.Trick.Ready > 0 && d(6) >= m.Trick.Ready
		if m.Trick.Range > 1 && g.trick(f, g.prey()...) && !m.Trick.Quick {
			ways := g.ways(f.ID, steps, m.Nimble)
			if p := g.think(f, ways); p.who != nil {
				go_(ways, p.to)
			} else if len(g.prey()) > 0 {
				go_(g.chase(f, steps))
			}
			return
		}
	}
	for i := range count {
		ways := g.ways(f.ID, steps, m.Nimble)
		p := g.think(f, ways)
		if p.who == nil {
			if i > 0 || steps == 0 || len(g.prey()) == 0 {
				return
			}
			ways, to := g.chase(f, 2*steps)
			if to != at[f.ID] {
				g.event("", "%s runs closer.", "%s lari mendekat.", f.Name)
			}
			go_(ways, to)
			return
		}
		if !go_(ways, p.to) {
			return
		}
		if i == count-1 && m.Trick != nil && apart(at[f.ID], at[p.who.ID]) <= m.Trick.Range && g.trick(f, p.who) {
			return
		}
		blow := p.blow
		if x := m.Opener; x != nil && blow == m.Attack && !p.who.Effects.has(x.Does) && (!x.Alone || d(2) == 1) {
			blow = *x
		}
		if g.foeStrike(f, p.who, blow); !f.alive() || blow.Alone {
			return
		}
	}
}

// breathe walks to where the breath catches the most heroes. It reports false when it would catch none.
func (g *Party) breathe(f *Foe, ways map[int]way, walk func(map[int]way, int) bool) bool {
	b, here := f.monster().Breath, g.Combat.Spots[f.ID]
	to, best := here, Area{}
	for sq, w := range ways {
		if sq != here && (b.Area != "cone" || !g.open(sq)) {
			continue
		}
		for _, a := range g.areas(sq, false, b.Area, b.Size) {
			if a.score -= w.cost; best.Hits == nil || a.score > best.score {
				to, best = sq, a
			}
			break
		}
	}
	if best.Hits == nil {
		return false
	}
	if !walk(ways, to) {
		return true
	}
	f.Breath = false
	if b.Spell && g.counter(f) {
		return true
	}
	dmg := roll(b.Dmg, false)
	if len(g.Seats) == 1 {
		dmg = (dmg + 1) / 2
	}
	g.event("fight", "%s uses %s!", "%s pakai %s!", f.Name, b.Name)
	for _, s := range g.prey() {
		if best.hits(s.ID) && !(b.Spell && g.globed(s)) {
			g.blast(s, dmg, b.Save, b.DC, b.Type, b.Name, f.Name)
		}
	}
	return true
}

// trick uses a foe's power on the first hero it works on, or on all of them.
// It reports false when it is not ready or would do nothing.
func (g *Party) trick(f *Foe, on ...*Seat) bool {
	k, at := f.monster().Trick, g.Combat.Spots
	on = slices.DeleteFunc(slices.Clone(on), func(s *Seat) bool {
		_, seen := g.sight(at[f.ID], at[s.ID])
		return !seen && !k.All || s.Effects.has(k.Does) && k.Does != "drained" || s.Effects.has("deaf") || k.Spell && g.globed(s) || apart(at[f.ID], at[s.ID]) > k.Range
	})
	if !f.Breath || len(on) == 0 {
		return false
	}
	f.Breath = false
	if !k.All {
		on = on[rand.IntN(len(on)):][:1]
	}
	g.event("fight", "%s uses %s!", "%s pakai %s!", f.Name, k.Name)
	if k.Spell && g.counter(f) {
		return true
	}
	for _, s := range on {
		if g.heroSave(s, k.Save, k.DC, k.Name, false) {
			if k.All {
				s.Effects.add(Effect{ID: "deaf"}) // the song has no hold on them any more
			}
			continue
		}
		n := 0
		if k.Dmg != "" {
			n = g.hurtHero(s, roll(k.Dmg, false), k.Type, f.Name)
			g.event("bad", "%s takes %d damage.", "%s kena %d damage.", s.Hero.Name, n)
		}
		g.suffer(f, s, k.Does, k.DC, n)
	}
	return true
}

// globed reports whether a hero is safe from the spells of foes.
func (g *Party) globed(s *Seat) bool {
	return slices.ContainsFunc(g.Seats, func(x *Seat) bool { return x.Effects.has("globe") && g.touches(x, s, 2) == nil })
}

// counter lets a hero break a foe's spell with Counterspell.
func (g *Party) counter(f *Foe) bool {
	const id = "counterspell"
	if f.Effects.has("befuddled") {
		g.event("good", "%s forgets how the spell goes.", "%s lupa cara pakai mantranya.", f.Name)
		return true
	}
	for _, s := range g.prey() {
		if _, seen := g.sight(g.Combat.Spots[s.ID], g.Combat.Spots[f.ID]); !seen || !g.ready(s, id) {
			continue
		}
		s.paySlot(id)
		g.Combat.Reacted = append(g.Combat.Reacted, s.ID)
		if !f.save("con", s.Sheet().SpellDC) {
			g.event("good", "%s breaks the spell before it works (Counterspell).", "%s ngegagalin mantra itu sebelum jadi (Counterspell).", s.Hero.Name)
			return true
		}
		g.event("", "%s tries to break the spell, but it holds (Counterspell).", "%s nyoba ngegagalin mantra itu, tapi nggak mempan (Counterspell).", s.Hero.Name)
	}
	return false
}

// linger is what the magic around a foe does to it at the start of its turn. It reports true when the foe loses the turn.
func (g *Party) linger(f *Foe) (sick bool) {
	if f.Effects.has("banished") {
		return false
	}
	for _, z := range slices.Clone(g.Combat.Fields) {
		s, err := g.Seat(z.By)
		if err == nil && f.alive() && slices.Contains(z.Cells, g.Combat.Spots[f.ID]) && g.burn(s, f, z.Spell, z.Up) && rules.Spells[z.Spell].Effect == "poisoned" {
			g.event("", "%s is too sick to act.", "%s mual sampai nggak bisa ngapa-ngapain.", f.Name)
			sick = true
		}
	}
	for _, s := range g.standing() {
		if f.alive() && s.guards(g, f) {
			g.burn(s, f, s.Conc, s.Up)
			f.Effects.add(Effect{ID: "slowed"})
		}
		if f.alive() && s.Effects.has("nimbus") && apart(g.Combat.Spots[s.ID], g.Combat.Spots[f.ID]) <= s.Hero.aura() {
			sh := s.Sheet()
			g.event("", "Holy light burns %s for %d damage.", "Cahaya suci ngebakar %s, %d damage.", f.Name, g.hurtFoe(f, sh.Prof+sh.Mods["cha"], "radiant"))
		}
	}
	return sick
}

// burn is one touch of a lasting spell. It reports whether the foe failed its save.
func (g *Party) burn(s *Seat, f *Foe, spell string, up int) bool {
	sp := rules.Spells[spell]
	dmg, saved := 0, f.save(sp.Save, s.Sheet().SpellDC)
	if sp.Dmg != "" {
		dmg = roll(sp.more(sp.Dmg, up), false)
	}
	if saved && !sp.Half {
		dmg = 0
	} else if saved {
		dmg /= 2
	}
	if dmg > 0 {
		g.event("", "%s hurts %s for %d damage.", "%s nyakitin %s, %d damage.", sp.Name, f.Name, dmg)
		g.hurtFoe(f, dmg, sp.Type)
	}
	if !saved && f.alive() && (sp.Effect == "prone" || sp.Effect == "restrained") && !f.Effects.has(sp.Effect) {
		g.condition(f, Effect{ID: sp.Effect, Src: s.ID, Conc: sp.Conc && sp.Effect != "prone", DC: s.Sheet().SpellDC, Spell: spell})
	}
	return !saved
}

// guards reports whether a foe is close to a hero with spirits around them.
func (s *Seat) guards(g *Party, f *Foe) bool {
	return s.Effects.has("guardians") && !f.Effects.has("banished") && apart(g.Combat.Spots[s.ID], g.Combat.Spots[f.ID]) <= rules.Spells[s.Conc].Size/5
}

// guard lets the spirits around the acting hero touch the foes they have come close to, once a turn.
func (g *Party) guard(s *Seat) {
	for _, f := range g.Combat.living() {
		if s.guards(g, f) && g.Combat.Turn.once("guard:"+f.ID) {
			g.burn(s, f, s.Conc, s.Up)
		}
	}
}

// extra is the blow that a foe has left at the end of its turn, unless it is busy holding someone with magic.
func (g *Party) extra(f *Foe) {
	at, x := g.Combat.Spots, f.monster().Extra
	if !f.alive() || len(g.Seats) == 1 || f.Effects.has("dazed") || slices.ContainsFunc(g.Seats, func(s *Seat) bool { return s.bound(f) }) {
		return
	}
	for range max(1, f.monster().Extras) {
		for _, s := range g.prey() {
			if _, seen := g.sight(at[f.ID], at[s.ID]); seen && f.alive() && apart(at[f.ID], at[s.ID]) <= x.Range {
				g.event("fight", "%s uses %s!", "%s pakai %s!", f.Name, x.Name)
				g.foeStrike(f, s, *x)
				break
			}
		}
	}
}

// suffer is what a foe does to a hero besides the damage.
func (g *Party) suffer(f *Foe, s *Seat, what string, dc, dmg int) {
	name, k := s.Hero.Name, f.monster().Trick
	if s.HP <= 0 || what == "" || what != "drained" && s.Effects.has(what) || what == "drained" && s.Effects.has("lifeward") {
		return
	}
	if s.Effects.has("unbound") && slices.Contains([]string{"grappled", "restrained", "paralyzed"}, what) {
		g.event("good", "Nothing can hold %s.", "Nggak ada yang bisa nahan %s.", name)
		return
	}
	charm := what == "lured"
	if charm && s.Effects.has("mindblank") || (what == "scared" || what == "poisoned") && s.Effects.has("feast") {
		g.event("good", "That has no hold on %s.", "Itu nggak mempan ke %s.", name)
		return
	}
	if raging := s.Effects.has("rage") && s.Hero.is("barbarian", 6); (charm && (raging || g.guardian(s, 7) != nil)) || what == "scared" && (raging || s.Effects.has("heroism") || g.guardian(s, 10) != nil) || what == "poisoned" && s.Hero.is("druid", 10) {
		g.event("good", "That has no hold on %s.", "Itu nggak mempan ke %s.", name)
		return
	}
	if charm || what == "scared" { // Countercharm
		for _, x := range g.prey() {
			if x.Hero.is("bard", 7) && !slices.Contains(g.Combat.Reacted, x.ID) && !x.Effects.has(idle...) && g.touches(x, s, 6) == nil {
				g.Combat.Reacted = append(g.Combat.Reacted, x.ID)
				g.event("", "%s plays a bold tune, so %s can resist once more (Countercharm).", "%s mainin lagu pemberani, jadi %s bisa nyoba nahan sekali lagi (Countercharm).", x.Hero.Name, name)
				if g.heroSave(s, "wis", dc, g.tr("the magic", "sihir itu"), false) {
					return
				}
				break
			}
		}
	}
	e := Effect{ID: what, Src: f.ID, DC: dc, Conc: k != nil && k.Conc}
	switch what {
	case "drained":
		if x := s.Effects.find(what); x != nil {
			dmg += x.N
			s.Effects.drop(what)
		}
		e.N = dmg
		g.event("bad", "%s’s life drains away: %d fewer hit points at most, until a long rest.", "Tenaga hidup %s kesedot: batas nyawanya turun %d sampai tidur semalaman.", name, dmg)
	case "paralyzed":
		if !e.Conc { // the claws of a ghoul
			if s.Hero.Species == "elf" || g.heroSave(s, "con", dc, f.Name, false) {
				return
			}
			e.DC = 0
		}
		g.event("bad", "%s cannot move a muscle and loses a turn.", "%s kaku nggak bisa gerak, jadi giliran berikutnya lewat.", name)
	case "lured":
		g.event("bad", "%s is enchanted and can only walk toward the song.", "%s kehipnotis, dan cuma bisa jalan ke arah nyanyian itu.", name)
	case "scared":
		g.event("bad", "%s is terrified and hits less often until the fear passes.", "%s ketakutan, jadi serangannya sering meleset sampai takutnya hilang.", name)
	case "grappled":
		g.event("bad", "%s is held by %s and cannot walk. Break free first!", "%s dipegangin %s dan nggak bisa jalan. Lepasin diri dulu!", name, f.Name)
	case "restrained":
		e.DC = 10 // a web gives way easily
		g.event("bad", "%s is stuck and cannot walk. Break free first!", "%s terjerat dan nggak bisa jalan. Lepasin diri dulu!", name)
	case "prone":
		g.event("bad", "%s falls down. Getting up costs half of the next walk.", "%s jatuh. Bangunnya makan setengah langkah giliran berikutnya.", name)
	case "poisoned":
		g.event("bad", "%s is poisoned and hits less often for a while.", "%s keracunan, jadi serangannya lebih sering meleset sebentar.", name)
	}
	s.Effects.add(e)
	if what == "drained" {
		s.HP = min(s.HP, s.maxHP())
	}
	if s.Effects.has(idle...) {
		g.endConc(s)
	}
}

// heldBy reports whether a foe has this hero in its grip.
func (s *Seat) heldBy(f *Foe) bool {
	return slices.ContainsFunc(s.Effects, func(e Effect) bool { return e.ID == "grappled" && e.Src == f.ID })
}

// bound reports whether a foe keeps a spell going on this hero.
func (s *Seat) bound(f *Foe) bool {
	return slices.ContainsFunc(s.Effects, func(e Effect) bool { return e.Conc && e.Src == f.ID })
}

// free ends what a foe does to a hero.
func (s *Seat) free(f *Foe, what ...string) {
	s.Effects = slices.DeleteFunc(s.Effects, func(e Effect) bool { return e.Src == f.ID && slices.Contains(what, e.ID) })
}

// loosen ends the grips and spells of foes that can no longer keep them up.
func (g *Party) loosen() {
	at := g.Combat.Spots
	for _, f := range g.Combat.Foes {
		out := !f.alive() || f.Effects.has(idle...)
		for _, s := range g.Seats {
			if s.heldBy(f) && (out || s.HP <= 0 || apart(at[f.ID], at[s.ID]) > f.monster().Attack.Range) {
				s.free(f, "grappled")
			}
			if out {
				s.free(f, "poisoned")
				if s.bound(f) {
					s.free(f, f.monster().Trick.Does)
				}
			}
		}
	}
}

// steps is how far the acting hero can still walk.
func (g *Party) steps(s *Seat) int {
	if s.Effects.has("grappled", "restrained") {
		return 0
	}
	if s.Effects.has("prone") {
		return max(0, g.Combat.Turn.Steps-s.Sheet().Speed/2)
	}
	return g.Combat.Turn.Steps
}

// rise gets a hero up, once nothing holds them. It takes half of their steps.
func (g *Party) rise(s *Seat) {
	if s.Effects.has("prone") && !s.Effects.has("grappled", "restrained") {
		s.Effects.drop("prone")
		g.Combat.Turn.Steps = max(0, g.Combat.Turn.Steps-s.Sheet().Speed/2)
	}
}

// follow walks an enchanted hero toward the singer.
func (g *Party) follow(s *Seat, to string) {
	at := g.Combat.Spots
	ways, best := g.ways(s.ID, g.steps(s), false), at[s.ID]
	for sq := range cols * rows {
		if _, ok := ways[sq]; ok && g.open(sq) && apart(sq, at[to]) < apart(best, at[to]) {
			best = sq
		}
	}
	g.event("", "%s walks toward the song as if in a dream.", "%s jalan ke arah nyanyian kayak lagi mimpi.", s.Hero.Name)
	g.walk(s.ID, ways, best, false, func() bool { return s.HP > 0 })
}

// blast is an area that catches a hero, who takes half with a good save.
func (g *Party) blast(s *Seat, dmg int, save string, dc int, kind, why, by string) {
	agile := save == "dex" && (s.Hero.is("monk", 7) || s.Hero.is("rogue", 7)) && !s.Effects.has(idle...) // Evasion
	if g.heroSave(s, save, dc, why, false) {
		if dmg /= 2; agile {
			g.event("good", "%s slips away unharmed (Evasion).", "%s ngelak tanpa luka (Evasion).", s.Hero.Name)
			return
		}
	} else if agile {
		dmg /= 2
	}
	g.event("bad", "%s takes %d damage.", "%s kena %d damage.", s.Hero.Name, g.hurtHero(s, dmg, kind, by))
}

// foeStrike is one attack of a foe on a hero.
func (g *Party) foeStrike(f *Foe, s *Seat, a Blow) {
	from, to := g.Combat.Spots[f.ID], g.Combat.Spots[s.ID]
	cover, _ := g.sight(from, to)
	if x := s.Effects.find("sanctuary"); x != nil && !f.save("wis", x.DC) {
		g.event("good", "%s cannot bring itself to attack %s.", "%s nggak tega nyerang %s.", f.Name, s.Hero.Name)
		return
	}
	ac, n := s.Sheet().AC+cover, apart(from, to)
	pack := f.monster().Pack && slices.ContainsFunc(g.bodies(), func(b body) bool { return !b.hero && b.able && b.id != f.ID && apart(b.at, to) <= 1 })
	m, held := f.monster(), s.heldBy(f) && a.Held != ""
	if held {
		a.Dmg = a.Held
	}
	fury := m.Fury == "own" && f.HP <= f.Max/2 || m.Fury == "theirs" && s.HP < s.maxHP()
	r := d20(a.Hit, !(s.Hero.is("rogue", 18) && !s.Effects.has(idle...)) && (pack || held || fury || s.Effects.has("reckless", "restrained") || s.Effects.has(helpless...) || s.Effects.has("prone") && n <= 1),
		s.Effects.has("foresight", "holyaura", "dodge", "hidden", "blur", "invisible", "unseen") || s.Effects.has("prone") && n > 1 || (s.Effects.has("evilward") && f.monster().Unnatural) || f.Effects.has("restrained", "poisoned", "prone", "sapped", "blinded", "weakened", "cowed", "scared", "dancing") || slices.ContainsFunc(s.Effects, func(e Effect) bool { return e.ID == "braced" && e.Src == f.ID }) || f.Effects.has("grappled") && !f.held(s) || n > a.Range || (a.Long > a.Range && g.pressed(false, from)), false)
	f.Effects.drop("sapped")
	r.Total -= f.bane()
	far := ""
	if a.Long > a.Range {
		far = g.tr(" from a distance", " dari jauh")
	}
	crit := r.Pick == 20 || r.Pick != 1 && r.Total >= ac && n <= 1 && s.Effects.has(helpless...)
	if b := g.heckler(); b != nil && !crit && r.Pick != 1 && r.Total >= ac && r.Total < ac+b.Hero.muse()/2 {
		b.Uses["inspire"]--
		g.Combat.Reacted = append(g.Combat.Reacted, b.ID)
		n := d(b.Hero.muse())
		r.Total -= n
		g.event("", "%s mocks %s, who loses focus (−%d).", "%s ngeledek %s sampai buyar konsentrasinya (−%d).", b.Hero.Name, f.Name, n)
	}
	if !crit && r.Pick != 1 && r.Total >= ac && r.Total < ac+5 && g.ready(s, "shield") {
		s.paySlot("shield")
		g.Combat.Reacted = append(g.Combat.Reacted, s.ID)
		s.Effects.add(Effect{ID: "shield"})
		ac += 5
		g.event("good", "%s raises a magic shield just in time (Shield).", "%s masang perisai sihir tepat waktu (Shield).", s.Hero.Name)
	}
	if !crit && (r.Pick == 1 || r.Total < ac) {
		g.event("", "%s attacks %s%s and misses (%d against AC %d).", "%s nyerang %s%s tapi meleset (%d lawan AC %d).", f.Name, s.Hero.Name, far, r.Total, ac)
		return
	}
	if x := s.Effects.find("mirror"); x != nil && !f.Effects.has("blinded") {
		for range x.N {
			if d(6) < 3 {
				continue
			}
			if x.N--; x.N == 0 {
				s.Effects.drop("mirror")
			}
			g.event("good", "%s hits only a mirror image of %s.", "%s cuma kena bayangan %s.", f.Name, s.Hero.Name)
			return
		}
	}
	hit, charged := roll(a.Dmg, crit), a.Charge != "" && f.run >= 4
	if a.Sly != "" && r.Adv > 0 {
		hit += roll(a.Sly, crit)
	}
	if charged {
		hit += roll(a.Charge, crit)
		a.Does = "prone"
	}
	if f.Effects.has("weakened") {
		hit = max(0, hit-d(8))
	}
	if !slices.Contains(g.Combat.Reacted, s.ID) && !s.Effects.has(idle...) {
		was, less := hit, hit
		switch {
		case s.Hero.is("monk", 13) || s.Hero.is("monk", 3) && slices.Contains([]string{"bludgeoning", "piercing", "slashing"}, a.Type):
			less = max(0, hit-d(10)-s.Sheet().Mods["dex"]-s.Hero.Level)
			g.event("", "%s deflects the blow (−%d).", "%s nangkis serangannya (−%d).", s.Hero.Name, was-less)
		case s.Hero.is("rogue", 5), s.Hero.is("ranger", 15):
			less /= 2
			g.event("", "%s dodges most of the blow (−%d).", "%s ngelak dari sebagian besar serangan (−%d).", s.Hero.Name, was-less)
		}
		if hit = less; less < was {
			g.Combat.Reacted = append(g.Combat.Reacted, s.ID)
		}
	}
	dmg := g.hurtHero(s, hit, a.Type, f.Name)
	if a.Plus != "" {
		dmg += g.hurtHero(s, roll(a.Plus, crit), a.PlusType, f.Name)
	}
	if crit {
		g.event("bad", "%s lands a critical hit on %s%s for %d damage.", "Telak banget! Serangan %s kena %s%s, %d damage.", f.Name, s.Hero.Name, far, dmg)
	} else {
		g.event("bad", "%s hits %s%s for %d damage (%d against AC %d).", "Serangan %s kena %s%s, %d damage (%d lawan AC %d).", f.Name, s.Hero.Name, far, dmg, r.Total, ac)
	}
	if s.Hero.has("multiattack") {
		s.Effects.add(Effect{ID: "braced", Src: f.ID})
	}
	if s.Effects.has("fireshield") && n <= 1 && s.HP > 0 {
		g.event("good", "Flames burn %s for %d damage.", "Api ngebakar %s, %d damage.", f.Name, g.hurtFoe(f, roll("2d8", false), "fire"))
		if !f.alive() {
			return
		}
	}
	if x := s.Effects.find("holyaura"); x != nil && n <= 1 && f.monster().Unnatural && !f.Effects.has("blinded") && !f.save("con", x.DC) {
		g.condition(f, Effect{ID: "blinded", Once: true})
	}
	if a.Pull > 0 && s.HP > 0 {
		g.drag(s, from, a.Pull)
	}
	g.suffer(f, s, a.Does, a.DC, dmg)
	if dmg > 0 && n <= 1 && f.alive() && s.HP > 0 && s.Hero.is("barbarian", 10) && !slices.Contains(g.Combat.Reacted, s.ID) && !s.Effects.has(idle...) { // Retaliation
		g.Combat.Reacted = append(g.Combat.Reacted, s.ID)
		g.event("good", "%s strikes right back!", "%s langsung bales nyerang!", s.Hero.Name)
		g.strike(s, f, s.Sheet().melee())
		return
	}
	if _, seen := g.sight(to, from); dmg > 0 && seen && n <= rules.Spells["hellish-rebuke"].Range/5 && g.ready(s, "hellish-rebuke") {
		g.rebuke(s, f)
	}
}

// rebuke burns a foe that has just hurt a hero.
func (g *Party) rebuke(s *Seat, f *Foe) {
	sp, sh := rules.Spells["hellish-rebuke"], s.Sheet()
	level, _ := s.paySlot("hellish-rebuke")
	g.Combat.Reacted = append(g.Combat.Reacted, s.ID)
	dmg := roll(sp.more(sp.Dmg, level-sp.Level), false)
	if f.save(sp.Save, sh.SpellDC) {
		dmg /= 2
	}
	g.event("good", "%s answers with hellfire (Hellish Rebuke): %s takes %d damage.", "%s langsung bales pakai api neraka (Hellish Rebuke): %s kena %d damage.", s.Hero.Name, f.Name, g.hurtFoe(f, dmg, sp.Type))
}

// heckler is a bard who can spoil a foe's attack with Cutting Words.
func (g *Party) heckler() *Seat {
	for _, s := range g.prey() {
		if s.Hero.is("bard", 3) && s.Uses["inspire"] > 0 && !slices.Contains(g.Combat.Reacted, s.ID) && !s.Effects.has(idle...) {
			return s
		}
	}
	return nil
}

/* ---------- what the acting player sees ---------- */

type squareView struct {
	At   int      `json:"at"`
	Cost int      `json:"cost"`
	Via  []int    `json:"via"`
	Risk []string `json:"risk,omitempty"` // foes that get a free attack
}

type boardView struct {
	Reach []squareView              `json:"reach"`
	Aims  map[string]map[string]Aim `json:"aims"`  // weapon or spell, then foe
	Areas map[string][]Area         `json:"areas"` // spell or breath
	Near  []string                  `json:"near"`  // friends close enough to touch
}

func (g *Party) board(s *Seat) *boardView {
	c, sh := g.Combat, s.Sheet()
	here, free := c.Spots[s.ID], c.Turn.Free || s.Effects.has("hidden", "invisible", "unseen")
	v := &boardView{Aims: map[string]map[string]Aim{}, Areas: map[string][]Area{}, Reach: []squareView{}}
	ways := g.ways(s.ID, g.steps(s), free)
	for sq := range cols * rows {
		if w := ways[sq]; w.cost > 0 && g.open(sq) {
			q := squareView{At: sq, Cost: w.cost, Via: route(ways, sq)}
			if !free {
				q.Risk = g.leaving(true, here, q.Via)
			}
			v.Reach = append(v.Reach, q)
		}
	}
	aims := func(id string, a Attack) {
		v.Aims[id] = map[string]Aim{}
		for _, f := range c.living() {
			if x, err := g.aim(s, f, a); err == nil {
				v.Aims[id][f.ID] = x
			}
		}
	}
	for _, a := range sh.Attacks {
		aims(a.ID, a)
	}
	for id := range grips {
		aims(id, sh.fist)
	}
	for _, id := range slices.Concat(sh.Cantrips, sh.Spells) {
		if sp := rules.Spells[id]; !s.canCast(id) {
			continue
		} else if sp.Area != "" {
			v.Areas[id] = g.areas(here, true, sp.Area, sp.Size/5)
		} else if sp.hostile() {
			aims(id, sh.spell(id))
		}
	}
	if sp := rules.Spells[s.Conc]; sp.Again != "" && sp.Area != "" {
		v.Areas["again:"+s.Conc] = g.areas(here, true, sp.Area, sp.Size/5)
	}
	if sh.Breath != "" {
		v.Areas["breath"] = g.areas(here, true, "cone", 0)
	}
	if s.Effects.has("dragonbreath") {
		v.Areas["exhale"] = g.areas(here, true, "cone", 0)
	}
	if s.Hero.has("travel") {
		v.Areas["blinksteps"] = g.areas(here, true, "step", 6)
	}
	if s.Hero.is("druid", 3) {
		v.Areas["land"] = g.areas(here, true, "ball", 2)
	}
	for _, x := range g.Seats {
		if x != s && !x.Dead && apart(here, c.Spots[x.ID]) <= 1 {
			v.Near = append(v.Near, x.ID)
		}
	}
	return v
}
