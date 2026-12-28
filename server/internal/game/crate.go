package game

import (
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

var crateLoot = []struct {
	share int
	item  Item
}{
	{30, Item{Kind: AmmoItem}},
	{22, Item{Kind: MedkitItem}},
	{12, gunItem(rules.Uzi)},
	{11, gunItem(rules.Shotgun)},
	{10, gunItem(rules.AK47)},
	{8, gunItem(rules.PaintGun)},
	{4, gunItem(rules.AWP)},
	{3, gunItem(rules.Bazooka)},
	{3, Item{Kind: SudoItem}},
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
	total := 0
	for _, l := range crateLoot {
		total += l.share
	}
	n := w.rng.IntN(total)
	for _, l := range crateLoot {
		if n -= l.share; n < 0 {
			return l.item
		}
	}
	return crateLoot[0].item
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
