package game

import (
	"slices"

	"github.com/mlange-42/ark/ecs"

	"github.com/gunsurvival/gunsurvival/server/internal/rules"
)

const (
	longestStop = 8 * rules.TickRate
	// timeRuns at least so long before it can stand still again.
	timeRuns = 3 * rules.TickRate
	// What somebody shoots meanwhile flies so far, in ticks, and then hangs in the air.
	hangsAfter = 7
	// It also stops so far in front of a body, for everybody to see what is about to happen.
	hangsBefore = 24
)

// timeStop is when everything stands still but for a few players and what belongs to them. Bullets hang in the
// air, and all fly on at once when it is over. [World.Halt] is something else: there nobody moves.
type timeStop struct {
	left   int // ticks
	movers []PlayerID
	// The last one was from began until ended, in ticks of the world.
	began, ended uint32
}

func (t *timeStop) moves(s *Seat) bool { return s != nil && slices.Contains(t.movers, s.ID) }

// seen tells whether time stood still on a screen that showed the world of that tick.
func (t *timeStop) seen(tick uint32) bool {
	return t.began > 0 && tick >= t.began && (t.left > 0 || tick < t.ended)
}

// stopTime lets only s move for some ticks. Whoever stops the time while it stands can move, too, but not for longer.
func (w *World) stopTime(s *Seat, ticks int) {
	t := &w.stop
	if t.left > 0 {
		if !t.moves(s) {
			t.movers = append(t.movers, s.ID)
			w.freeze()
		}
		return
	}
	if ticks <= 0 || t.ended > 0 && w.tick < t.ended+timeRuns {
		return
	}
	*t = timeStop{left: min(ticks, longestStop), movers: []PlayerID{s.ID}, began: w.tick}
	for q := w.bullets.Query(); q.Next(); {
		// Clients forget about the bullets that they drew by themselves, and see where these are.
		b := q.Get()
		b.hangs, b.Fired = true, false
	}
	w.freeze()
}

// startTime ends it early, or in time.
func (w *World) startTime() {
	if w.stop.began == 0 || w.stop.ended > 0 {
		return
	}
	w.stop.left, w.stop.ended = 0, w.tick
	for q := w.bullets.Query(); q.Next(); {
		q.Get().hangs = false
	}
	w.freeze()
}

// passTime is a system.
func (w *World) passTime() {
	if w.stop.left == 0 {
		return
	}
	if w.schedule.at > 0 {
		w.schedule.at++
	}
	w.stop.left--
	alive := slices.ContainsFunc(w.stop.movers, func(id PlayerID) bool { return w.alive(w.seat(id)) })
	if w.stop.left == 0 || !alive {
		w.startTime()
		return
	}
	w.freeze() // also those who came in the meantime
}

// hang keeps a bullet where it is, by letting it be born later. It tells whether it did.
func (w *World) hang(b *Bullet) bool {
	if w.stop.left == 0 {
		return false
	}
	if !b.hangs && w.tick-b.Born < hangsAfter && !w.nearlyHits(b) {
		return false
	}
	b.hangs = true
	b.Born++
	return true
}

func (w *World) nearlyHits(b *Bullet) bool {
	next := b.flying
	if !next.Step(w.Map) {
		return true
	}
	at, size := b.flying.Place, w.gun(b.By.Gun).Size
	for q := w.targets.Query(); q.Next(); {
		place, body, health := q.Get()
		if health.Now > 0 && q.Entity() != b.shooter &&
			rules.Meets(at, next.X-at.X, next.Y-at.Y, rules.Circle{Place: *place, Radius: body.Radius + size + hangsBefore}) <= 1 {
			q.Close()
			return true
		}
	}
	return false
}

// standsStill is for a creature: only those of whoever can move go on.
func (w *World) standsStill(e ecs.Entity) bool {
	if w.stop.left == 0 {
		return false
	}
	b := w.beast.Get(e)
	return b == nil || !w.stop.moves(b.owner)
}
