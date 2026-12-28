package game

import (
	"math"

	"github.com/mlange-42/ark/ecs"

	"github.com/gunsurvival/gunsurvival/server/internal/rules"
)

const (
	bugs = 2
	// newBugShare is the chance of a missing one, whenever creatures are counted.
	newBugShare = 0.15
	maxBugs     = 8
	// regressionShare of fixes bring two new ones.
	regressionShare = 0.3

	bugReach = 75
	bugOrbit = 66 // around its host
	bugSpins = 0.055
	bugStays = 14 * rules.TickRate
)

// A bug hurts nobody. It finds somebody and crawls around on their screen, until it is
// shot off them: by others, or by its host with some timing.
func (w *World) bugThinks(self ecs.Entity) {
	b, at := w.beast.Get(self), w.place.Get(self)
	if b.host != nil && !w.alive(b.host) {
		b.host = nil
	}
	if b.host == nil {
		prey, distance := w.prey(*at, statsOf(Bug).sight)
		switch {
		case prey == nil || w.player.Get(prey.entity).bugged > 0:
			w.wander(self)
		case distance > bugReach:
			w.walk(self, *w.place.Get(prey.entity), 1)
		default:
			b.host, b.bored = prey, bugStays
			w.happen(Bugged, *at)
		}
		return
	}
	b.bored--
	if b.bored == 0 {
		// Nobody knows why, but it cannot be reproduced any more.
		w.happen(Fixed, *at)
		w.remove(self)
		return
	}
	w.player.Get(b.host.entity).bugged = 2 // for as long as this goes on
	host := *w.place.Get(b.host.entity)
	b.Aim = float64(w.tick) * bugSpins
	sin, cos := math.Sincos(b.Aim)
	*at = rules.Place{X: host.X + bugOrbit*cos, Y: host.Y + bugOrbit*sin}
	b.Aim += math.Pi / 2
}

func (w *World) bugDied(self ecs.Entity, _ Blame) {
	at := *w.place.Get(self)
	switch {
	case w.chance(regressionShare) && len(w.kindred(Bug)) < maxBugs:
		w.happen(Regression, at)
		for range 2 {
			w.newBeast(Bug, w.around(at, 150, 250, 20))
		}
	case w.chance(0.4):
		w.dropItem(at, Item{Kind: MedkitItem})
		w.happen(Fixed, at)
	default:
		w.happen(Fixed, at)
	}
	w.remove(self)
}

// kindred are all creatures of a kind.
func (w *World) kindred(kind BeastKind) (found []ecs.Entity) {
	for q := w.beasts.Query(); q.Next(); {
		if _, _, b, _ := q.Get(); b.Kind == kind {
			found = append(found, q.Entity())
		}
	}
	return found
}
