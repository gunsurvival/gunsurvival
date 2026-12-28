package game

import (
	"github.com/mlange-42/ark/ecs"

	"github.com/gunsurvival/gunsurvival/server/internal/rules"
)

// What just happened, for clients to show and play a sound.
type What int

const (
	Explosion What = iota
	Rustle
	Taunt
	CrateHit
	CrateBroke
	Pickup
	Bite
	Splat
	Paged
	Honk
	Death
	Squeal
	Incoming   // a rocket from above
	Poof       // it was a decoy
	Reborn     // PHP is not dead
	Borrowed   // by the crab
	Restarted  // a pod, by the others
	Bugged     // somebody has one now
	Fixed      // a bug
	Regression // two more bugs
	Answered   // by the sign
	Duplicate  // the sign knows nothing
	Rooted     // somebody used sudo

	// For laws: like Poof, Reborn and Answered, without what the forest says to them.

	Smoke
	Rise
	Sparkle
)

// Happening is over at once, but stays listed until everyone has heard of it.
type Happening struct{ What What }

func (w *World) happen(what What, at rules.Place) {
	w.later(func() {
		ecs.NewMap4[Thing, rules.Place, Happening, Lifetime](w.ecs).
			NewEntity(w.newThing(), &at, &Happening{what}, &Lifetime{lingerTicks})
	})
}
