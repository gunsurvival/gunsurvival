package game

import (
	"math"

	"github.com/mlange-42/ark/ecs"

	"github.com/gunsurvival/gunsurvival/server/internal/rules"
)

const (
	graveHealth   = 70
	graveRadius   = 34
	graveLifetime = 60 * rules.TickRate
	hauntedShare  = 0.3 // of graves have crawlers in them
	// The stone of a law stands longer, and there is more below it.
	lawGraveHealth   = 200
	lawGraveLifetime = 5 * graveLifetime
	lawGraveLoot     = 3
	// Epitaphs is how many inscriptions clients know.
	Epitaphs = 32
)

// Grave keeps what its owner carried, until somebody shoots it.
type Grave struct {
	Owner   PlayerID
	Epitaph int
	// Law is what is written on the stone of a law, "" on those of players.
	Law  string
	loot []Item
}

func (w *World) bury(owner PlayerID, at rules.Place, loot []Item) {
	w.newGrave(at, Grave{Owner: owner, Epitaph: w.rng.IntN(Epitaphs), loot: loot}, graveHealth, graveLifetime)
}

// buryLaw puts up a stone somewhere for a law that is over.
func (w *World) buryLaw(r *Ruling) {
	loot := make([]Item, 0, lawGraveLoot)
	for range lawGraveLoot {
		loot = append(loot, w.pickLoot())
	}
	w.newGrave(w.freePlace(graveRadius), Grave{Law: r.Name + "\ngit blame: " + r.Author, loot: loot}, lawGraveHealth, lawGraveLifetime)
}

func (w *World) newGrave(at rules.Place, g Grave, health, ticks int) {
	w.later(func() {
		e := ecs.NewMap6[Thing, rules.Place, Body, Health, Grave, OnDeath](w.ecs).NewEntity(
			w.newThing(), &at, &Body{graveRadius}, &Health{health, health}, &g, &OnDeath{(*World).graveBroke})
		w.lifetime.Add(e, &Lifetime{ticks})
	})
}

func (w *World) graveBroke(self ecs.Entity, _ Blame) {
	at, grave := *w.place.Get(self), w.grave.Get(self)
	w.happen(CrateBroke, at)
	w.dropLoot(at, grave.loot)
	if w.chance(hauntedShare) {
		for i := range 3 {
			sin, cos := math.Sincos(float64(i) * 2)
			w.newBeast(Crawler, rules.Place{X: at.X + cos*30, Y: at.Y + sin*30})
		}
	}
	w.remove(self)
}
