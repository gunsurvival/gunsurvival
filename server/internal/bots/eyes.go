package bots

import (
	"math"
	"slices"

	"github.com/gunsurvival/gunsurvival/server/internal/game"
	"github.com/gunsurvival/gunsurvival/server/internal/rules"
)

const (
	// forgets whom it did not see for so long.
	forgets = 8 * rules.TickRate
	// lost is after how long somebody is a surprise again.
	lost = rules.TickRate / 2
)

// sight is somebody that it saw, and what it makes of them.
type sight struct {
	rules.Place

	player game.PlayerID // 0 for a creature
	thing  uint32
	first,
	last int
	vx, vy   float64 // units per tick
	health   float64 // as a share
	attacked int     // when they shot at it
	safe     bool    // nothing hurts them now
}

func (s *sight) is(player game.PlayerID, thing uint32) bool {
	return s.player == player && s.thing == thing
}

// key is never 0.
func (s *sight) key() uint64 { return uint64(s.player)<<32 | uint64(s.thing) }

// notice takes over what is in view, and forgets the rest slowly.
func (b *Bot) notice() {
	v := b.view
	for i := range v.Players {
		p := &v.Players[i]
		if v.Self.Team != 0 && p.Team == v.Self.Team {
			b.known = slices.DeleteFunc(b.known, func(s sight) bool { return s.is(p.ID, 0) })
			continue
		}
		s := b.see(p.ID, 0, p.Place)
		s.health, s.safe = float64(p.Health)/float64(max(1, p.MaxHealth)), p.Protected
	}
	for i := range v.Beasts {
		b.see(0, v.Beasts[i].ID, v.Beasts[i].Place).health = v.Beasts[i].Health
	}
	b.known = slices.DeleteFunc(b.known, func(s sight) bool { return b.tick-s.last > forgets })
	if v.Self.Health < b.health {
		b.feelPain()
	}
	b.health = v.Self.Health
	b.listen()
}

func (b *Bot) see(player game.PlayerID, thing uint32, at rules.Place) *sight {
	i := slices.IndexFunc(b.known, func(s sight) bool { return s.is(player, thing) })
	if i < 0 {
		b.known = append(b.known, sight{Place: at, player: player, thing: thing, first: b.tick, last: b.tick, attacked: -1 << 20})
		return &b.known[len(b.known)-1]
	}
	s := &b.known[i]
	if gap := b.tick - s.last; gap > lost {
		s.first, s.vx, s.vy = b.tick, 0, 0
	} else if gap > 0 {
		vx, vy := (at.X-s.X)/float64(gap), (at.Y-s.Y)/float64(gap)
		if math.Hypot(vx, vy) > rules.MaxStep { // that was a teleport
			vx, vy = 0, 0
		}
		s.vx, s.vy = (s.vx+vx)/2, (s.vy+vy)/2
	}
	s.Place, s.last = at, b.tick
	return s
}

// feelPain finds out who that was, from where the bullets come.
func (b *Bot) feelPain() {
	b.hurt = b.tick
	self := b.view.Self
	const close1 = 90
	best := float64(close1)
	var from *game.Bullet
	for _, shot := range b.view.Bullets {
		if shot.By.Player == 0 || shot.By.Player == self.ID {
			continue
		}
		if d := missesBy(shot.From, shot.Angle, self.Place); d < best {
			best, from = d, shot
		}
	}
	if from == nil {
		return
	}
	who := from.By.Player
	if b.Feels(who) == Love {
		b.Feel(who, Hate, revenge)
	}
	i := slices.IndexFunc(b.known, func(s sight) bool { return s.is(who, 0) })
	if i < 0 {
		// It knows where to look, and no more.
		b.known = append(b.known, sight{Place: from.From, player: who, first: b.tick, last: b.tick - lost - 1, health: 1})
		i = len(b.known) - 1
	}
	b.known[i].attacked = b.tick
}

// missesBy is how far a shot passes from a place, or a lot if it flies away from it.
func missesBy(from rules.Place, direction float64, at rules.Place) float64 {
	sin, cos := math.Sincos(direction)
	dx, dy := at.X-from.X, at.Y-from.Y
	if dx*cos+dy*sin < 0 {
		return math.MaxFloat64
	}
	return math.Abs(dx*sin - dy*cos)
}

// listen looks up when something loud happens.
func (b *Bot) listen() {
	for i := range b.view.Happenings {
		h := &b.view.Happenings[i]
		if h.ID <= b.heard {
			continue
		}
		b.heard = h.ID
		loud := h.What == game.Explosion || h.What == game.Death || h.What == game.Taunt || h.What == game.Rustle
		if loud && b.target < 0 && b.view.Self.Distance(h.Place) > 2*rules.PlayerRadius && b.maybe(0.6) {
			b.hand.glance, b.hand.glances = angle(b.view.Self.Place, h.Place), b.tick+b.between(20, 60)
		}
	}
}

func (b *Bot) lastSeen(player game.PlayerID) rules.Place {
	for i := range b.known {
		if b.known[i].is(player, 0) {
			return b.known[i].Place
		}
	}
	return b.feet.goal
}

func (b *Bot) inSight(s *sight) bool { return b.tick-s.last < thinksEvery }

// choose decides whom to fight. Whoever is chosen stays it, unless another one is much more pressing.
func (b *Bot) choose(m *rules.Map) {
	b.target = -1
	self := b.view.Self
	best := math.MaxFloat64
	for i := range b.known {
		s := &b.known[i]
		ordered := b.order.Hunt != nil && b.order.Hunt.Player == s.player && (s.player != 0 || b.order.Hunt.Thing == s.thing)
		if !b.inSight(s) || s.safe || !ordered && b.Feels(s.player) == Love && s.player != 0 {
			continue
		}
		// Nobody sees everybody at once.
		if b.tick-s.first < b.reaction() {
			continue
		}
		d := self.Distance(s.Place)
		score := d + 150*s.health
		if s.key() == b.hand.who {
			score -= 180
		}
		if b.tick-s.attacked < 3*rules.TickRate {
			score -= 350
		}
		if s.player != 0 && b.Feels(s.player) == Hate {
			score -= 700
		}
		if ordered {
			score -= 5000
		}
		if !b.gun.Ghost && blocked(m, self.Place, s.Place) {
			score += 300
		}
		if score < best {
			best, b.target = score, i
		}
	}
	if b.target >= 0 && self.Distance(b.known[b.target].Place) < 700 {
		b.lastFight = b.tick
	}
}

// reaction is how long it takes to notice somebody, in ticks.
func (b *Bot) reaction() int {
	slow := 26 - 16*b.now.skill
	if b.tick-b.lastFight < 2*rules.TickRate {
		slow *= 0.6 // it is awake
	}
	return int(slow)
}

// blocked is whether a rock is in the way of a shot.
func blocked(m *rules.Map, from, to rules.Place) bool {
	for _, r := range m.Rocks {
		if rules.Meets(from, to.X-from.X, to.Y-from.Y, r) <= 1 {
			return true
		}
	}
	return false
}
