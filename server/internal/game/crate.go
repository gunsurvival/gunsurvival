package game

import (
	"maps"
	"slices"

	"github.com/mlange-42/ark/ecs"

	"github.com/gunsurvival/gunsurvival/server/internal/rules"
)

const (
	crateHealth = 45
	crates      = 24
	// newCrateEvery is in ticks, while there are fewer than crates.
	newCrateEvery = 3 * rules.TickRate
	// A new crate does not appear in front of anybody.
	outOfSight = 1000

	runawayShare  = 0.14 // of crates grow legs when they are shot
	emptyBoxShare = 0.3  // of crates stay whole enough to wear
)

// Crate stands around and hides something.
type Crate struct {
	runaway bool
	// installed crates have nothing in them, and go away again.
	installed bool
}

// crateLoot is what they hold, by how likely it is.
var crateLoot = map[string]int{
	ammoWord: 30, "medkit": 22, "uzi": 12, "shotgun": 11, "ak47": 10, "paintgun": 8, "awp": 4, "bazooka": 3, "sudo": 3,
}

func (w *World) newCrate(at rules.Place, crate Crate) {
	w.later(func() {
		e := ecs.NewMap7[Thing, rules.Place, Body, Health, Crate, OnShot, OnDeath](w.ecs).NewEntity(
			w.newThing(), &at, &Body{rules.CrateRadius}, &Health{crateHealth, crateHealth},
			&crate, &OnShot{(*World).crateShot}, &OnDeath{(*World).crateBroke})
		if crate.installed {
			w.lifetime.Add(e, &Lifetime{installedFor})
		}
	})
}

func (w *World) crateShot(self ecs.Entity, _ Blame) {
	at := *w.place.Get(self)
	w.happen(CrateHit, at)
	if w.crate.Get(self).runaway {
		w.remove(self)
		w.newRunaway(at)
	}
}

func (w *World) crateBroke(self ecs.Entity, _ Blame) {
	at := *w.place.Get(self)
	w.happen(CrateBroke, at)
	if w.crate.Get(self).installed {
		w.remove(self)
		return
	}
	loot := []Item{w.pickLoot()}
	if w.chance(emptyBoxShare) {
		loot = append(loot, Item{Kind: BoxItem})
	}
	w.dropLoot(at, loot)
	w.remove(self)
}

func (w *World) pickLoot() Item {
	loot := w.book.World.Loot
	names := slices.Sorted(maps.Keys(loot)) // the same order every time
	total := 0
	for _, name := range names {
		total += loot[name]
	}
	if total == 0 {
		return Item{Kind: AmmoItem}
	}
	n := w.rng.IntN(total)
	for _, name := range names {
		if n -= loot[name]; n < 0 {
			item, _ := w.itemOf(name)
			return item
		}
	}
	return Item{Kind: AmmoItem}
}

// placeCrate puts a new one on a free spot that nobody looks at.
func (w *World) placeCrate(anywhere bool) {
	for range 10 {
		at := w.Map.Spots[w.rng.IntN(len(w.Map.Spots))].Place
		taken := false
		for q := w.crates.Query(); q.Next(); {
			if _, other, _ := q.Get(); *other == at {
				taken = true
			}
		}
		if !taken && (anywhere || w.toNearestPlayer(at) > outOfSight) {
			w.newCrate(at, Crate{runaway: w.chance(runawayShare)})
			w.flush()
			return
		}
	}
}
