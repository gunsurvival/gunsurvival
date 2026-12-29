package bots

import (
	"math"

	"github.com/gunsurvival/gunsurvival/server/internal/rules"
)

// hand is the one on the mouse. It is pulled to where the bot looks like by a spring, so it starts slowly, swings
// a little past the target and comes back.
type hand struct {
	at, speed float64
	want      float64 // the angle, when nobody is to be shot
	// follows is what moves on between two thoughts.
	follows         bool
	target          rules.Place
	vx, vy          float64
	missX, missY    float64 // where it thinks they are, besides where they are
	nextMiss        int
	held            int // for how many thoughts it has had this target
	who             uint64
	burst           int // ticks: shoots while above 0, pauses while below
	tolerance       float64
	clear           bool // to shoot
	glance          float64
	glances, looked int // until when, and when the next one is due
}

// aimHand decides where to point, and whether to shoot.
func (b *Bot) aimHand(m *rules.Map) {
	h, self := &b.hand, b.view.Self
	h.follows, h.clear = false, false
	if b.target >= 0 {
		s := &b.known[b.target]
		b.track(s)
		d := self.Distance(s.Place)
		inReach := d < 0.95*b.reach+2*rules.PlayerRadius
		h.clear = inReach && (b.gun.Ghost || !blocked(m, self.Place, s.Place)) && b.gun.Blast*0.8 < d
		// In a bush, whoever comes closer can be let come.
		if b.view.Self.Hidden && d > 330 && b.tick-b.hurt > 2*rules.TickRate && b.now.sneaky > 0.5 {
			h.clear = false
		}
		return
	}
	h.who = 0
	if at, found := b.shootable(m); found {
		h.follows, h.target, h.vx, h.vy, h.missX, h.missY = true, at, 0, 0, 0, 0
		h.tolerance, h.clear = 0.12, true
		return
	}
	switch {
	case b.tick < h.glances:
		h.want = h.glance
	case b.tick > h.looked:
		h.looked = b.tick + b.between(60, 260)
		h.glance, h.glances = b.rng.Float64()*2*math.Pi, b.tick+b.between(18, 50)
	case b.in.MoveX != 0 || b.in.MoveY != 0:
		h.want = math.Atan2(b.in.MoveY, b.in.MoveX)
	default:
	}
}

// track aims at somebody: ahead of them, and not exactly.
func (b *Bot) track(s *sight) {
	h := &b.hand
	if who := s.key(); h.who != who {
		h.who, h.held, h.nextMiss = who, 0, 0
	}
	h.held++
	h.follows = true
	flight := 0.0
	d := b.view.Self.Distance(s.Place)
	if b.gun.BulletSpeed > 0 {
		flight = d / b.gun.BulletSpeed * rules.TickRate * (0.4 + 0.6*b.now.skill)
	}
	h.vx, h.vy = s.vx, s.vy
	h.target = rules.Place{X: s.X + s.vx*flight, Y: s.Y + s.vy*flight}
	if b.tick >= h.nextMiss {
		h.nextMiss = b.tick + b.between(20, 55)
		// It gets better the longer it follows somebody, and worse when they are quick or it hurts.
		miss := (18 + 0.09*d) * (1.25 - b.now.skill) * (1 + 1.6*math.Exp(-float64(h.held)/5)) * (1 + math.Hypot(s.vx, s.vy)/8)
		if b.tick-b.hurt < 30 {
			miss *= 1.3
		}
		h.missX, h.missY = miss*b.rng.NormFloat64(), miss*b.rng.NormFloat64()
	}
	h.tolerance = math.Atan2(1.6*rules.PlayerRadius+b.gun.Size, max(d, 1)) + b.gun.Scatter/2
}

// shootable is a crate or a grave that may hold something.
func (b *Bot) shootable(m *rules.Map) (at rules.Place, found bool) {
	if b.tick < b.typing || b.Hiding() || b.closeUp() && b.reach < 60 || b.order.HoldFire {
		return at, false
	}
	self := b.view.Self
	best := min(420, 0.9*b.reach)
	try := func(p rules.Place) {
		if d := self.Distance(p); d < best && b.gun.Blast < d && !blocked(m, self.Place, p) {
			best, at, found = d, p, true
		}
	}
	for i := range b.view.Crates {
		try(b.view.Crates[i].Place)
	}
	for i := range b.view.Graves {
		try(b.view.Graves[i].Place)
	}
	return at, found
}

// moveHand runs in every tick.
func (b *Bot) moveHand() {
	h := &b.hand
	want := h.want
	if h.follows {
		h.target.X += h.vx
		h.target.Y += h.vy
		me := b.view.Self.Place
		since := float64(b.tick % thinksEvery)
		me.X += b.in.MoveX * since * rules.PlayerSpeed / rules.TickRate
		me.Y += b.in.MoveY * since * rules.PlayerSpeed / rules.TickRate
		want = angle(me, rules.Place{X: h.target.X + h.missX, Y: h.target.Y + h.missY}) - b.gun.Turn
	}
	quick := 0.035 + 0.07*b.now.skill
	if !h.follows {
		quick = 0.02
	}
	const damping = 0.8 // of what would just not swing past it
	h.speed += turnTo(h.at, want)*quick - h.speed*2*math.Sqrt(quick)*damping
	const fastest = 0.35 // radians per tick
	h.speed = max(-fastest, min(h.speed, fastest))
	h.at = math.Remainder(h.at+h.speed, 2*math.Pi)
	b.in.Aim = h.at

	h.burst = toZero(h.burst)
	ready := h.clear && !b.order.HoldFire && math.Abs(turnTo(h.at, want)) < h.tolerance
	if h.burst == 0 && ready {
		h.burst = b.between(15, 50)
	}
	b.in.Shoot = h.burst > 0 && ready
	if h.burst == 1 { // a finger needs a rest
		h.burst = -b.between(6, 22)
	}
}

func toZero(n int) int {
	switch {
	case n > 0:
		return n - 1
	case n < 0:
		return n + 1
	default:
		return 0
	}
}
