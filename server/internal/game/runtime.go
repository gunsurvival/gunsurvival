package game

import (
	"math"

	"github.com/mlange-42/ark/ecs"

	"github.com/gunsurvival/gunsurvival/server/internal/rules"
)

// Runtime is the one programming language that a player has installed. It comes out of a
// creature, does one thing, and stays behind in the grave.
type Runtime int

const (
	NoRuntime Runtime = iota
	Golang            // the power key sends a goroutine that looks like its owner
	Java              // coffee: runs faster
	Node              // the power key installs a crate
	Python            // slithers: moving gives nobody away in a bush
	Rust              // memory safe: hurts less
	PHP               // is not dead. Once
)

const (
	decoyCooldown = 8 * rules.TickRate
	decoyLifetime = 10 * rules.TickRate
	crateCooldown = 4 * rules.TickRate
	crateReach    = 96
	// How long a crate from a player stands.
	installedFor = 40 * rules.TickRate

	rustTakes   = 0.65 // of the damage
	rebornTicks = rules.TickRate
	// decoyIDs are above those of players, who share a list with them.
	decoyIDs = 1 << 23
)

// install swaps the runtime for another, and drops the old one.
func (w *World) install(player ecs.Entity, r Runtime, at rules.Place) bool {
	p := w.player.Get(player)
	if p.runtime == r || p.runtime != NoRuntime && !w.uses(player) {
		return false
	}
	if p.runtime != NoRuntime {
		w.dropItem(at, Item{Kind: RuntimeItem, Runtime: p.runtime})
	}
	p.runtime, p.cooldown = r, 0
	w.hands.Get(player).Fast = r == Java
	return true
}

// usePower is what the power key does.
func (w *World) usePower(s *Seat) {
	p, at, hands := w.player.Get(s.entity), *w.place.Get(s.entity), w.hands.Get(s.entity)
	if p.cooldown > 0 {
		return
	}
	switch p.runtime {
	case Golang:
		p.cooldown = decoyCooldown
		w.newDecoy(s, at, hands.Aim)
	case Node:
		sin, cos := math.Sincos(hands.Aim)
		spot := rules.Place{X: at.X + cos*crateReach, Y: at.Y + sin*crateReach}
		if !w.Map.Free(spot, rules.CrateRadius) || w.toNearestOther(s, spot) < rules.CrateRadius+rules.PlayerRadius {
			return
		}
		p.cooldown = crateCooldown
		w.newCrate(spot, Crate{installed: true})
	case NoRuntime, Java, Python, Rust, PHP: // these just work
	default:
	}
}

func (w *World) toNearestOther(self *Seat, at rules.Place) float64 {
	nearest := math.Inf(1)
	for _, s := range w.seats {
		if s != self && w.alive(s) {
			nearest = min(nearest, at.Distance(*w.place.Get(s.entity)))
		}
	}
	return nearest
}

// survives tells whether PHP is not dead after all.
func (w *World) survives(player ecs.Entity) bool {
	p := w.player.Get(player)
	if p == nil || p.runtime != PHP {
		return false
	}
	p.runtime = NoRuntime
	p.timer = rebornTicks
	w.hands.Get(player).Protected = true
	w.health.Get(player).Now = 1
	w.happen(Reborn, *w.place.Get(player))
	return true
}

// Decoy runs straight on and looks like its owner.
type Decoy struct {
	owner *Seat
	aim   float64
}

func (w *World) newDecoy(owner *Seat, at rules.Place, aim float64) {
	w.later(func() {
		trail := Trail{}
		for i := range trail {
			trail[i] = at
		}
		e := ecs.NewMap7[Thing, rules.Place, Body, Health, Trail, Decoy, Mind](w.ecs).NewEntity(
			w.newThing(), &at, &Body{rules.PlayerRadius}, &Health{1, 1}, &trail, &Decoy{owner, aim}, &Mind{(*World).decoyThinks})
		w.onDeath.Add(e, &OnDeath{(*World).decoyBroke})
		w.lifetime.Add(e, &Lifetime{decoyLifetime})
	})
}

func (w *World) decoyThinks(self ecs.Entity) {
	at, d := w.place.Get(self), w.decoy.Get(self)
	sin, cos := math.Sincos(d.aim)
	const step = float64(rules.PlayerSpeed) / rules.TickRate
	want := rules.Place{X: at.X + cos*step, Y: at.Y + sin*step}
	next := w.Map.PushOut(want, rules.PlayerRadius)
	if next.Distance(want) > 0.8*step {
		d.aim += 0.6 // around whatever is in the way
	}
	*at = next
}

func (w *World) decoyBroke(self ecs.Entity, _ Blame) {
	w.happen(Poof, *w.place.Get(self))
	w.remove(self)
}
