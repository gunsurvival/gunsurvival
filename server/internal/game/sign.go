package game

import (
	"github.com/mlange-42/ark/ecs"

	"github.com/gunsurvival/gunsurvival/server/internal/rules"
)

const (
	signs      = 2
	signRadius = 50
	// readTicks is how long one has to stand there and read. Two read faster.
	readTicks   = 3 * rules.TickRate
	closedTicks = 40 * rules.TickRate
)

// Sign has the answer to everything, for whoever stands still long enough to read it.
type Sign struct {
	read     int    // ticks
	lastRead uint32 // the tick in which somebody last did
	opens    uint32 // the tick in which it can be read again
}

func (w *World) newSign(at rules.Place) {
	w.later(func() {
		ecs.NewMap5[Thing, rules.Place, Body, Sign, OnTouch](w.ecs).
			NewEntity(w.newThing(), &at, &Body{signRadius}, &Sign{}, &OnTouch{(*World).signTouched})
	})
}

func (w *World) signTouched(self, reader ecs.Entity) {
	s := w.sign.Get(self)
	if w.tick < s.opens || w.player.Get(reader).still == 0 {
		return
	}
	if s.lastRead+1 < w.tick {
		s.read = 0
	}
	s.lastRead = w.tick
	s.read++
	if s.read < readTicks {
		return
	}
	s.read, s.opens = 0, w.tick+closedTicks
	at := *w.place.Get(self)
	answers := []rules.GunKind{rules.AK47, rules.Shotgun, rules.AWP, rules.Gatling, rules.Bazooka}
	switch luck := w.rng.Float64(); {
	case luck < 0.6:
		w.happen(Answered, at)
		w.dropLoot(at, []Item{w.gunItem(answers[w.rng.IntN(len(answers))]), {Kind: AmmoItem}})
	case luck < 0.75: // it worked in 2009
		w.happen(Answered, at)
		w.dropLoot(at, []Item{w.gunItem(rules.PaintGun), {Kind: BoxItem}})
	default:
		w.happen(Duplicate, at)
	}
}

// progress is how much of the sign somebody has read, as a share.
func (s *Sign) progress(tick uint32) float64 {
	if tick > s.lastRead+2 {
		return 0
	}
	return float64(s.read) / readTicks
}
