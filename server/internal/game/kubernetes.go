package game

import (
	"math"

	"github.com/mlange-42/ark/ecs"

	"github.com/gunsurvival/gunsurvival/server/internal/rules"
)

const (
	replicas = 3
	// restartTicks is how long the others need to replace a pod.
	restartTicks = 5 * rules.TickRate

	podNearest, podFarthest = 230, 360 // from whom it shoots at
	podShoots               = 50
	podStrays               = 220 // from the others
)

// Cluster is what the pods of one deployment share. As long as one of them runs, it brings
// the others back.
type Cluster struct {
	until uint32 // the tick in which everybody goes home
	due   uint32 // the tick of the next restart
	down  bool
}

// deploy brings a cluster to somebody.
func (w *World) deploy() {
	s := w.someoneAlive()
	if s == nil {
		return
	}
	c := &Cluster{until: w.tick + guestLifetime}
	at := w.around(*w.place.Get(s.entity), 600, 850, 60)
	for range replicas {
		w.newPod(c, at)
	}
}

func (w *World) newPod(c *Cluster, near rules.Place) {
	w.spawnBeast(&Beast{Kind: Pod, cluster: c}, w.around(near, 80, 150, w.stats(Pod).radius), int(c.until-w.tick))
}

func (w *World) running(c *Cluster) (pods []ecs.Entity) {
	for q := w.beasts.Query(); q.Next(); {
		if _, _, b, health := q.Get(); b.cluster == c && health.Now > 0 {
			pods = append(pods, q.Entity())
		}
	}
	return pods
}

func (w *World) podThinks(self ecs.Entity) {
	at, b := *w.place.Get(self), w.beast.Get(self)
	pods := w.running(b.cluster)
	if len(pods) == 0 {
		return // it is dead itself, and only waits to be told
	}
	if len(pods) < replicas && self == pods[0] && w.tick >= b.cluster.due && w.tick+rules.TickRate < b.cluster.until {
		b.cluster.due = w.tick + restartTicks
		w.newPod(b.cluster, at)
		w.happen(Restarted, at)
	}
	b.wait = max(0, b.wait-1)
	prey, distance := w.prey(at, w.stats(Pod).sight)
	if prey == nil {
		if other := *w.place.Get(pods[0]); at.Distance(other) > podStrays {
			w.walk(self, other, 1)
		} else {
			w.wander(self)
		}
		return
	}
	target := *w.place.Get(prey.entity)
	switch {
	case distance > podFarthest:
		w.walk(self, target, 1)
	case distance < podNearest:
		w.walk(self, target, -1)
	default: // stands and serves
	}
	b.Aim = math.Atan2(target.Y-at.Y, target.X-at.X)
	if b.wait == 0 {
		b.wait = podShoots
		w.shoot(self, at, b.Aim+(w.rng.Float64()-0.5)*0.3, rules.Uzi, Blame{Cause: ByPod, Gun: rules.Uzi}, 0)
	}
}

func (w *World) podDied(self ecs.Entity, by Blame) {
	at, c := *w.place.Get(self), w.beast.Get(self).cluster
	w.happen(CrateBroke, at)
	switch {
	case c.down:
	case len(w.running(c)) > 0:
		c.due = w.tick + restartTicks
	default:
		c.down = true
		w.dropLoot(at, []Item{w.gunItem(rules.Gatling), {Kind: SudoItem}, {Kind: MedkitItem}, {Kind: AmmoItem}, {Kind: MedkitItem}})
	}
	w.beastGone(self, by)
}
