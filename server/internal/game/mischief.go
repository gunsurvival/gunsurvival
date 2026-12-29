package game

import (
	"math"
	"strings"

	"github.com/mlange-42/ark/ecs"

	"github.com/gunsurvival/gunsurvival/server/internal/rules"
)

// Mischief is what the world does to everybody at once, every now and then.
type Mischief int

const (
	NoMischief    Mischief = iota
	NpmInstall             // crates with legs, everywhere
	StandUp                // the clown brought its team
	OnCall                 // more daemons than usual, and they want something
	FridayDeploy           // look up
	Docker                 // everybody is in a container
	MergeConflict          // everybody is where somebody else was
	KubectlApply           // three pods, and killing one is not enough
	DarkMode               // nobody sees far
	StopTheWorld           // the garbage collector needs everybody to stand still
	CookieConsent          // free cookies, and nothing is free
	mischiefs

	// DropTable never comes by itself: somebody has to be called that.
	DropTable
	// Sudo is not the world's idea either: somebody became root.
	Sudo
	// Wish is news too: somebody can pay for one.
	Wish
)

// Warning is something that everybody should know.
type Warning struct {
	Kind Mischief
	Who  PlayerID // whose fault it is, 0 for nobody
}

const (
	mischiefEvery = 150 * rules.TickRate // at least, and up to half as long again
	// Everybody is told this long before it starts.
	mischiefWarning = 3 * rules.TickRate

	rainTicks     = 9 * rules.TickRate
	rainEvery     = 14
	fallTicks     = 75 // how long a rocket can be seen coming
	rainAround    = 420
	rainDamage    = 60
	rainRadius    = 150
	guestLifetime = 45 * rules.TickRate

	darkTicks = 18 * rules.TickRate
	// DarkSight is how far one sees then. Clients draw it.
	DarkSight = 380
	stopTicks = 5 * rules.TickRate / 2

	cookies    = 14
	trackTicks = 12 * rules.TickRate // after a cookie
)

// schedule says what comes when. Only one thing at a time.
type schedule struct {
	at   uint32 // the tick in which it starts, 0 for not planned yet
	next Mischief
	last Mischief
	// injected tells that somebody already had a name like that. Once is funny.
	injected bool
	// Ticks left of each.
	rain, dark, stopped int
}

// mischief is a system.
func (w *World) mischief() {
	if w.stop.left > 0 {
		return
	}
	s := &w.schedule
	if s.rain > 0 {
		s.rain--
		if s.rain%rainEvery == 0 {
			w.dropRocket()
		}
	}
	s.dark = max(0, s.dark-1)
	if s.stopped > 0 {
		s.stopped--
		if s.stopped == 0 {
			w.freeze()
		}
	}
	playing := w.someoneAlive() != nil
	switch {
	case len(w.Map.Spots) == 0 || !w.book.World.Mischief: // the empty map stays empty
	case s.at == 0 || !playing && w.tick >= s.at-mischiefWarning:
		s.at = w.tick + mischiefEvery + uint32(w.rng.IntN(mischiefEvery/2)) //nolint:gosec // small
	case w.tick == s.at-mischiefWarning:
		for s.next = s.last; s.next == s.last; {
			s.next = 1 + Mischief(w.rng.IntN(int(mischiefs)-1))
		}
		w.warnings = append(w.warnings, Warning{Kind: s.next})
	case w.tick == s.at:
		w.start(s.next)
		s.last, s.at = s.next, 0
	default:
	}
}

// TakeWarnings returns what everybody should know since the last call.
func (w *World) TakeWarnings() []Warning {
	warnings := w.warnings
	w.warnings = nil
	return warnings
}

// freeze stops everybody who has to stand still by now, and lets the others go. Rust has no
// garbage collector to wait for.
func (w *World) freeze() {
	for _, s := range w.seats {
		if w.alive(s) {
			p := w.player.Get(s.entity)
			w.hands.Get(s.entity).Frozen = w.halted > 0 || w.stop.left > 0 && !w.stop.moves(s) || w.schedule.stopped > 0 && p.runtime != Rust || p.frozen > 0
		}
	}
}

func (w *World) start(m Mischief) {
	switch m {
	case NpmInstall:
		w.invite(Runaway, 10)
	case StandUp:
		w.invite(Clown, 4)
	case OnCall:
		w.invite(Daemon, 7)
	case FridayDeploy:
		w.schedule.rain = rainTicks
	case Docker:
		for _, s := range w.seats {
			if w.alive(s) {
				w.hands.Get(s.entity).Boxed = true
				w.happen(Pickup, *w.place.Get(s.entity))
			}
		}
	case MergeConflict:
		w.swapPlaces()
	case DropTable:
		w.dropGuns()
	case KubectlApply:
		w.deploy()
	case DarkMode:
		w.schedule.dark = darkTicks
	case StopTheWorld:
		w.schedule.stopped = stopTicks
		w.freeze()
	case CookieConsent:
		for range cookies {
			if s := w.someoneAlive(); s != nil {
				w.dropItem(w.around(*w.place.Get(s.entity), 200, 800, ItemRadius), Item{Kind: CookieItem})
			}
		}
	case NoMischief, mischiefs, Sudo, Wish:
	default:
	}
}

// invite lets creatures appear around the players. They leave again after a while.
func (w *World) invite(kind BeastKind, count int) {
	for range count {
		s := w.someoneAlive()
		if s == nil {
			return
		}
		w.spawnBeast(&Beast{Kind: kind}, w.around(*w.place.Get(s.entity), 550, 900, 60), guestLifetime)
	}
}

// sanitize does not.
func (w *World) sanitize(name string) {
	if w.schedule.injected || len(w.Map.Spots) == 0 || !strings.Contains(strings.ToUpper(name), "DROP TABLE") {
		return
	}
	w.schedule.injected = true
	w.warnings = append(w.warnings, Warning{Kind: DropTable})
	w.start(DropTable)
	w.flush()
}

// dropGuns makes everybody let go of what they found.
func (w *World) dropGuns() {
	for _, s := range w.seats {
		if !w.alive(s) {
			continue
		}
		hands := w.hands.Get(s.entity)
		for range hands.Slots {
			if held := *hands.Held(); held.Gun != rules.NoGun && !w.gun(held.Gun).Endless {
				w.takeAway(hands)
				w.dropLoot(w.around(*w.place.Get(s.entity), 120, 200, ItemRadius), []Item{{Kind: GunItem, Held: held}})
			} else if hands.Slots[1-hands.Slot].Gun != rules.NoGun {
				hands.Slot = 1 - hands.Slot
			}
		}
	}
}

// swapPlaces moves every living player to where another one is.
func (w *World) swapPlaces() {
	var living []*Seat
	for _, s := range w.seats {
		if w.alive(s) {
			living = append(living, s)
		}
	}
	w.rng.Shuffle(len(living), func(i, j int) { living[i], living[j] = living[j], living[i] })
	places := make([]rules.Place, len(living))
	for i, s := range living {
		places[i] = *w.place.Get(s.entity)
	}
	for i, s := range living {
		to := places[(i+1)%len(places)]
		w.happen(Splat, places[i])
		w.moveTo(s.entity, to)
	}
}

// moveTo puts somebody elsewhere. Bullets that look into the past find them there too.
func (w *World) moveTo(e ecs.Entity, at rules.Place) {
	*w.place.Get(e) = at
	trail := w.trail.Get(e)
	for i := range trail {
		trail[i] = at
	}
}

// Falling is a rocket on its way down. It goes off when its lifetime is over.
type Falling struct{}

func (w *World) dropRocket() {
	s := w.someoneAlive()
	if s == nil {
		return
	}
	at := w.around(*w.place.Get(s.entity), 0, rainAround, 0)
	w.happen(Incoming, at)
	w.later(func() {
		ecs.NewMap4[rules.Place, Falling, Lifetime, OnExpiry](w.ecs).
			NewEntity(&at, &Falling{}, &Lifetime{fallTicks}, &OnExpiry{(*World).rocketLanded})
	})
}

func (w *World) rocketLanded(self ecs.Entity) {
	w.explode(*w.place.Get(self), rainRadius, rainDamage, Blame{Cause: BySky})
}

func (w *World) someoneAlive() *Seat {
	var living []*Seat
	for _, s := range w.seats {
		if w.alive(s) {
			living = append(living, s)
		}
	}
	if len(living) == 0 {
		return nil
	}
	return living[w.rng.IntN(len(living))]
}

// around is a random place at some distance from another, outside of anything solid.
func (w *World) around(at rules.Place, nearest, farthest, radius float64) rules.Place {
	sin, cos := math.Sincos(w.rng.Float64() * 2 * math.Pi)
	d := nearest + w.rng.Float64()*(farthest-nearest)
	return w.Map.PushOut(rules.Place{X: at.X + cos*d, Y: at.Y + sin*d}, radius)
}
