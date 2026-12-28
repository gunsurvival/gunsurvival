package game

import (
	"math"

	"github.com/mlange-42/ark/ecs"

	"github.com/gunsurvival/gunsurvival/server/internal/rules"
)

// The forest is somebody's production server, and these live in it. Each behaves like
// the language it is, and leaves its runtime behind.

const (
	languages = 5 // of them at once, never two of a kind

	goroutines  = 3
	javaSmells  = 900 // items, from this far
	javaHolds   = 12
	npmEvery    = 5 * rules.TickRate
	npmCrates   = 40 // nobody needs more than this many crates
	borrowTicks = 8 * rules.TickRate

	crabPinch, crabPinchEvery     = 10, 45
	pythonBite, pythonBiteEvery   = 22, 60
	elephantHit, elephantHitEvery = 28, 70
)

func runtimeItem(r Runtime) Item { return Item{Kind: RuntimeItem, Runtime: r} }

// A gopher that is shot runs on concurrently. One of them has the runtime.
func (w *World) gopherShot(self ecs.Entity, _ Blame) {
	at := *w.place.Get(self)
	lucky := w.rng.IntN(goroutines)
	for i := range goroutines {
		sin, cos := math.Sincos(w.rng.Float64() * 2 * math.Pi)
		b := &Beast{Kind: Goroutine}
		if i == lucky {
			b.loot = []Item{runtimeItem(Golang)}
		}
		w.spawnBeast(b, w.Map.PushOut(rules.Place{X: at.X + 40*cos, Y: at.Y + 40*sin}, 22), guestLifetime)
	}
	w.happen(Squeal, at)
	w.remove(self)
}

// Java collects garbage: whatever nobody has a reference to.
func (w *World) javaThinks(self ecs.Entity) {
	at, b := *w.place.Get(self), w.beast.Get(self)
	var garbage ecs.Entity
	nearest := float64(javaSmells)
	for q := w.items.Query(); q.Next(); {
		if _, there, item := q.Get(); item.Kind != takenItem && at.Distance(*there) < nearest {
			garbage, nearest = q.Entity(), at.Distance(*there)
		}
	}
	switch {
	case garbage == (ecs.Entity{}) || len(b.loot) >= javaHolds:
		w.wander(self)
	case nearest < statsOf(Cup).radius:
		b.loot = append(b.loot, *w.item.Get(garbage))
		w.item.Get(garbage).Kind = takenItem
		w.happen(Pickup, at)
		w.remove(garbage)
	default:
		w.walk(self, *w.place.Get(garbage), 1)
	}
}

// Node installs dependencies wherever it goes.
func (w *World) nodeThinks(self ecs.Entity) {
	at, b := *w.place.Get(self), w.beast.Get(self)
	w.wander(self)
	b.noises++
	if b.noises%npmEvery != 0 {
		return
	}
	standing := w.crates.Query()
	count := standing.Count()
	standing.Close()
	if count < npmCrates && w.toNearestPlayer(at) > rules.CrateRadius+rules.PlayerRadius {
		// Most packages are empty.
		w.newCrate(at, Crate{installed: !w.chance(0.3)})
		w.happen(CrateHit, at)
	}
}

// The crab only wants to borrow the gun. Mutably.
func (w *World) crabThinks(self ecs.Entity) {
	at, b := *w.place.Get(self), w.beast.Get(self)
	prey, distance := w.prey(at, statsOf(Crab).sight)
	if b.bored > 0 && len(b.loot) > 0 && prey != nil {
		b.bored--
		w.walk(self, *w.place.Get(prey.entity), -1)
		return
	}
	if prey == nil {
		w.wander(self)
		return
	}
	touching := distance-statsOf(Crab).radius-rules.PlayerRadius < reach
	if hands := w.hands.Get(prey.entity); touching && !hands.Held().Gun.Stats().Endless && !hands.Boxed {
		b.loot = append(b.loot, Item{Kind: GunItem, Held: *hands.Held()})
		b.bored = borrowTicks
		hands.TakeAway()
		w.happen(Borrowed, at)
		return
	}
	w.bite(self, prey, distance, crabPinch, crabPinchEvery, ByCrab)
}

func (w *World) pythonThinks(self ecs.Entity) {
	at := *w.place.Get(self)
	if prey, distance := w.prey(at, statsOf(Snake).sight); prey != nil {
		w.bite(self, prey, distance, pythonBite, pythonBiteEvery, ByPython)
		return
	}
	w.wander(self)
}

func (w *World) elephantThinks(self ecs.Entity) {
	at := *w.place.Get(self)
	if prey, distance := w.prey(at, statsOf(Elephant).sight); prey != nil {
		w.bite(self, prey, distance, elephantHit, elephantHitEvery, ByElephant)
		return
	}
	w.wander(self)
}

// People have been saying it for twenty years.
func (w *World) elephantDied(self ecs.Entity, by Blame) {
	b := w.beast.Get(self)
	if !b.reborn {
		b.reborn = true
		health := w.health.Get(self)
		health.Now = health.Max
		w.happen(Reborn, *w.place.Get(self))
		return
	}
	w.languageDied(self, by)
}

// languageDied leaves the runtime, and whatever the creature had in it.
func (w *World) languageDied(self ecs.Entity, by Blame) {
	at, b := *w.place.Get(self), w.beast.Get(self)
	loot := append([]Item{}, b.loot...)
	if r := statsOf(b.Kind).runtime; r != NoRuntime {
		loot = append(loot, runtimeItem(r))
	}
	if b.Kind == Package {
		loot = append(loot, Item{Kind: AmmoItem}, Item{Kind: AmmoItem}, Item{Kind: MedkitItem})
		w.happen(CrateBroke, at)
	}
	w.dropLoot(at, loot)
	w.beastGone(self, by)
}

// addLanguage brings one that is not there yet.
func (w *World) addLanguage(living *[beastKinds]int) {
	var missing []BeastKind
	here := 0
	for _, kind := range []BeastKind{Gopher, Cup, Package, Crab, Snake, Elephant} {
		if living[kind] == 0 {
			missing = append(missing, kind)
		} else {
			here++
		}
	}
	if here >= languages {
		return
	}
	kind := missing[w.rng.IntN(len(missing))]
	living[kind]++
	w.newBeast(kind, w.freePlace(60))
}
