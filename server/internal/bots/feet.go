package bots

import (
	"cmp"
	"math"
	"slices"

	"github.com/gunsurvival/gunsurvival/server/internal/game"
	"github.com/gunsurvival/gunsurvival/server/internal/rules"
)

// feet are the fingers on W, A, S and D.
type feet struct {
	goal    rules.Place
	bored   int // until when the goal is a good one
	waits   int // until when it stands around
	hides   bool
	last    rules.Place
	stuck   int     // for how many thoughts
	detour  int     // until when it only wants out of here
	side    float64 // 1 or -1: which way around things, and around people
	turns   int     // when it takes the other side
	dodges  int     // until when
	heading float64 // of the keys that are down
	walks   bool
	size    float64 // of the map
}

// Hiding is whether it waits in a bush for somebody to come by.
func (b *Bot) Hiding() bool { return b.feet.hides && b.tick < b.feet.waits }

// walk decides where to go and holds the keys for it.
func (b *Bot) walk(m *rules.Map, tuning *rules.Tuning) {
	f, me := &b.feet, b.view.Self.Place
	f.size = m.Size
	if f.side == 0 || b.tick > f.turns {
		f.side = float64(2*b.rng.IntN(2) - 1)
		f.turns = b.tick + b.between(25, 110)
	}
	if f.walks && me.Distance(f.last) < 2 {
		f.stuck++
	} else {
		f.stuck = 0
	}
	f.last = me
	if f.stuck > 2 && b.tick > f.detour {
		f.stuck, f.side = 0, -f.side
		f.goal, f.detour = ahead(me, b.rng.Float64()*2*math.Pi, 300), b.tick+b.between(20, 45)
	}
	direction, walks := b.direction(m)
	f.walks = walks
	if !walks {
		b.in.MoveX, b.in.MoveY = 0, 0
		return
	}
	direction = b.around(m, me, direction)
	// There are only eight ways to go, and nobody changes keys for a little.
	const key = math.Pi / 4
	if math.Abs(turnTo(f.heading, direction)) > 0.7*key || b.in.MoveX == 0 && b.in.MoveY == 0 {
		f.heading = math.Round(direction/key) * key
	}
	b.in.MoveY, b.in.MoveX = math.Sincos(f.heading - tuning.Steer)
}

// direction is where it would go if nothing was in the way.
func (b *Bot) direction(m *rules.Map) (float64, bool) {
	me, f, o := b.view.Self.Place, &b.feet, b.order
	to := func(at rules.Place, near float64) (float64, bool) { return angle(me, at), me.Distance(at) > near }
	if o.Stay {
		return 0, false
	}
	if way, runs := b.runFrom(o.Flee); runs {
		return way, true
	}
	if b.tick < f.detour {
		return to(f.goal, arrived)
	}
	if o.Go != nil {
		return to(*o.Go, arrived/2)
	}
	if o.Hunt != nil && (b.target < 0 || o.Near >= 0) {
		return to(o.Hunt.Place, max(o.Near, 5))
	}
	if way, dodges := b.dodge(); dodges {
		return way, true
	}
	if way, runs := b.afraid(); runs {
		return way, true
	}
	if b.tick < b.typing && b.tick-b.hurt > rules.TickRate {
		return 0, false
	}
	if b.target >= 0 {
		return b.dance(m, &b.known[b.target])
	}
	if b.tick < b.party {
		// Back and forth on what is left of them.
		if d := me.Distance(b.grave); d > 80 && d < 700 {
			return angle(me, b.grave), true
		}
		return math.Pi * float64(b.tick/12%2), true
	}
	return b.errand(m)
}

// runFrom goes away from all that is near.
func (b *Bot) runFrom(all []rules.Place) (way float64, runs bool) {
	me := b.view.Self.Place
	const far = 700
	x, y := 0.0, 0.0
	for _, from := range all {
		if d := max(1, me.Distance(from)); d < far {
			x += (me.X - from.X) / d * (far - d)
			y += (me.Y - from.Y) / d * (far - d)
			runs = true
		}
	}
	// Not into a corner.
	if runs {
		x += push(me.X, b.feet.size)
		y += push(me.Y, b.feet.size)
	}
	return math.Atan2(y, x), runs
}

func push(at, size float64) float64 {
	const edge = 400
	return 2 * (max(0, edge-at) - max(0, edge-(size-at)))
}

// dodge steps aside for a shot that is on its way, if it is quick enough to see it.
func (b *Bot) dodge() (way float64, dodges bool) {
	me, f := b.view.Self.Place, &b.feet
	if b.tick < f.dodges {
		return f.heading, true
	}
	for _, shot := range b.view.Bullets {
		if shot.Ended > 0 || shot.By.Player == b.view.Self.ID {
			continue
		}
		d := me.Distance(shot.From)
		if d > 250 && d < 900 && missesBy(shot.From, shot.Angle, me) < 60 && b.maybe(0.25*b.now.skill) {
			f.dodges = b.tick + b.between(8, 18)
			return shot.Angle + f.side*math.Pi/2, true
		}
	}
	return 0, false
}

// afraid runs from those it fears, and from everybody when it is hurt.
func (b *Bot) afraid() (way float64, runs bool) {
	var from []rules.Place
	hurt := b.wellness() < 0.55*(1-b.now.nerve)+0.05
	for i := range b.known {
		s := &b.known[i]
		fears := s.player != 0 && b.Feels(s.player) == Fear || b.now.nerve < 0.05
		cornered := b.view.Self.Distance(s.Place) < 120
		// Who is nearly dead themselves is worth a try.
		if b.tick-s.last < 2*rules.TickRate && (fears || hurt && s.health > 0.3 && !cornered) {
			from = append(from, s.Place)
		}
	}
	if len(from) == 0 {
		return 0, false
	}
	if at, found := b.medkit(); found && hurt {
		return angle(b.view.Self.Place, at), true
	}
	return b.runFrom(from)
}

// dance is how one moves while shooting at somebody: sideways, and as near as the gun likes it.
func (b *Bot) dance(m *rules.Map, s *sight) (way float64, walks bool) {
	me, f := b.view.Self.Place, &b.feet
	d := me.Distance(s.Place)
	toward := angle(me, s.Place)
	if b.closeUp() {
		// Not all into the middle, or a pack is one heap.
		return angle(me, ahead(s.Place, f.side+float64(b.view.Self.ID), 45)), d > 30
	}
	best := min(0.6*b.reach, 330+120*(0.5-b.now.nerve))
	if s.player != 0 && b.Feels(s.player) == Hate {
		best *= 0.7
	}
	if b.gun.Blast > 0 {
		best = max(best, 1.6*b.gun.Blast)
	}
	if b.reach == 0 {
		return toward + math.Pi, true
	}
	if !b.gun.Ghost && blocked(m, me, s.Place) {
		return toward + f.side*0.7, true
	}
	if b.view.Self.Hidden && !b.hand.clear {
		return 0, false
	}
	off := math.Atan((d - best) / 120) // 0 is all sideways
	if b.gun.Cooldown > 50 && math.Abs(off) < 0.5 && b.tick%180 < 60 {
		return 0, false // one stands still to aim well
	}
	return toward + f.side*(math.Pi/2-off), true
}

func (b *Bot) medkit() (at rules.Place, found bool) {
	best := 700.0
	for i := range b.view.Items {
		item := &b.view.Items[i]
		if d := b.view.Self.Distance(item.Place); d < best && (item.Kind == game.MedkitItem || item.Kind == game.CookieItem) {
			best, at, found = d, item.Place, true
		}
	}
	return at, found
}

// errand is what to do while nobody is here.
func (b *Bot) errand(m *rules.Map) (way float64, walks bool) {
	f, me := &b.feet, b.view.Self.Place
	if at, found := b.loot(); found {
		f.hides, f.waits = false, 0
		return angle(me, at), true
	}
	if b.tick < f.waits {
		return 0, false
	}
	if at, found := b.whereTheyWere(); found {
		return angle(me, at), true
	}
	if at, found := b.friend(); found && me.Distance(at) < 900 {
		return angle(me, at), me.Distance(at) > 170
	}
	if d := me.Distance(f.goal); b.tick < f.bored && d > arrived && f.goal != (rules.Place{}) {
		return angle(me, f.goal), true
	}
	if f.hides && m.InBush(me) {
		f.waits = b.tick + b.between(2, 3+int(8*b.now.sneaky))*rules.TickRate
		b.next(m)
		f.hides = true
		return 0, false
	}
	if b.maybe(0.45) {
		f.waits = b.tick + b.between(20, 140)
	}
	b.next(m)
	return angle(me, f.goal), true
}

// next is a new goal.
func (b *Bot) next(m *rules.Map) {
	f, me := &b.feet, b.view.Self.Place
	f.hides = false
	f.bored = b.tick + b.between(4, 11)*rules.TickRate
	const margin = 150
	f.goal = rules.Place{X: margin + b.rng.Float64()*(m.Size-2*margin), Y: margin + b.rng.Float64()*(m.Size-2*margin)}
	// Where a law sends everybody, something is going on.
	if n := len(b.view.Beacons); n > 0 && b.maybe(0.6) {
		f.goal = b.view.Beacons[b.rng.IntN(n)].Place
		return
	}
	if b.view.Self.Boxed {
		f.waits = b.tick + b.between(3, 10)*rules.TickRate
		return
	}
	if len(m.Bushes) > 0 && b.maybe(0.15+0.4*b.now.sneaky) {
		near := slices.MinFunc(m.Bushes, func(x, y rules.Circle) int {
			return cmp.Compare(math.Abs(me.Distance(x.Place)-600), math.Abs(me.Distance(y.Place)-600))
		})
		f.goal, f.hides = near.Place, true
	}
}

// whereTheyWere is where somebody went out of sight whom it still wants.
func (b *Bot) whereTheyWere() (at rules.Place, found bool) {
	newest := 0
	for i := range b.known {
		s := &b.known[i]
		hates := s.player != 0 && b.Feels(s.player) == Hate
		if s.player == 0 || b.inSight(s) || b.Feels(s.player) == Love || !hates && b.now.nerve < 0.4 {
			continue
		}
		if b.view.Self.Distance(s.Place) < 2*arrived {
			s.last = b.tick - forgets - 1 // nobody here
			continue
		}
		if s.last > newest {
			newest, at, found = s.last, s.Place, true
		}
	}
	return at, found
}

func (b *Bot) friend() (at rules.Place, found bool) {
	for i := range b.known {
		if s := &b.known[i]; s.player != 0 && b.Feels(s.player) == Love {
			return s.Place, true
		}
	}
	return at, false
}

// loot is the nearest thing worth a walk. What it stands on and still sees there is of no use to it.
func (b *Bot) loot() (at rules.Place, found bool) {
	self := b.view.Self
	best := 350 + 500*b.now.greedy
	for i := range b.view.Items {
		item := &b.view.Items[i]
		if b.useless[item.ID] > b.tick || !b.fancies(item) {
			continue
		}
		d := self.Distance(item.Place)
		if d < arrived/2 {
			b.useless[item.ID] = b.tick + ignores
			continue
		}
		if d < best {
			best, at, found = d, item.Place, true
		}
	}
	return at, found
}

func (b *Bot) fancies(item *game.SeenItem) bool {
	self := b.view.Self
	switch item.Kind {
	case game.MedkitItem:
		return b.wellness() < 0.95
	case game.CookieItem:
		return b.wellness() < 0.5
	case game.BoxItem:
		return !self.Boxed && b.now.sneaky > 0.7
	case game.GunItem:
		return self.Slots[0].Gun != item.Held.Gun && self.Slots[1].Gun != item.Held.Gun
	case game.RuntimeItem:
		return self.Runtime != item.Runtime
	case game.AmmoItem, game.SudoItem:
		return true
	default:
		return true
	}
}

// around looks for a way past what stands there, the one nearest to where it wants to go.
func (b *Bot) around(m *rules.Map, me rules.Place, direction float64) float64 {
	const looks = 130
	radius := b.view.Self.Radius()
	free := func(way float64) bool {
		to := ahead(me, way, looks)
		if to.X < radius || to.Y < radius || to.X > m.Size-radius || to.Y > m.Size-radius {
			return false
		}
		hits := func(c rules.Circle) bool {
			return rules.Meets(me, to.X-me.X, to.Y-me.Y, rules.Circle{Place: c.Place, Radius: c.Radius + radius - 4}) <= 1
		}
		return !slices.ContainsFunc(m.Rocks, hits) && !slices.ContainsFunc(m.Crates, func(at rules.Place) bool {
			return at != me && hits(rules.Circle{Place: at, Radius: rules.CrateRadius})
		})
	}
	for _, turn := range []float64{0, 0.45, 0.9, 1.4, 1.9, 2.5} {
		for _, side := range []float64{b.feet.side, -b.feet.side} {
			if way := direction + side*turn; free(way) {
				return way
			}
		}
	}
	return direction
}
