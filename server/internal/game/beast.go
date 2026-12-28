package game

import (
	"math"

	"github.com/mlange-42/ark/ecs"

	"github.com/gunsurvival/gunsurvival/server/internal/rules"
)

// BeastKind is a kind of creature.
type BeastKind int

const (
	Daemon BeastKind = iota
	Crawler
	Clown
	Runaway // a crate with legs

	// Those in languages.go.

	Gopher    // Go
	Goroutine // what a gopher becomes
	Cup       // Java
	Package   // Node
	Crab      // Rust
	Snake     // Python
	Elephant  // PHP

	Pod // of kubernetes.go
	Bug // of bug.go
	beastKinds
)

type beastStats struct {
	radius float64
	health int
	speed  float64 // units per second
	sight  float64
	think  func(w *World, self ecs.Entity)
	died   func(w *World, self ecs.Entity, by Blame)
	shot   func(w *World, self ecs.Entity, by Blame) // nil if it does not mind

	runtime Runtime // that it leaves behind
}

// statsOf is a function because the minds in it refer back to it.
func statsOf(kind BeastKind) beastStats {
	return [beastKinds]beastStats{
		Daemon:  {radius: 34, health: 60, speed: 255, sight: 520, think: (*World).daemonThinks, died: (*World).daemonDied},
		Crawler: {radius: 24, health: 20, speed: 285, sight: 600, think: (*World).crawlerThinks, died: (*World).beastGone},
		Clown:   {radius: 40, health: 110, speed: 170, sight: 620, think: (*World).clownThinks, died: (*World).clownDied},
		Runaway: {radius: rules.CrateRadius, health: 75, speed: 315, sight: 700, think: (*World).runawayThinks, died: (*World).runawayDied},

		Gopher:    {radius: 36, health: 40, speed: 190, sight: 380, think: (*World).runawayThinks, died: (*World).languageDied, shot: (*World).gopherShot},
		Goroutine: {radius: 22, health: 20, speed: 330, sight: 700, think: (*World).runawayThinks, died: (*World).languageDied},
		Cup:       {radius: 44, health: 170, speed: 125, think: (*World).javaThinks, died: (*World).languageDied, runtime: Java},
		Package:   {radius: 44, health: 120, speed: 150, think: (*World).nodeThinks, died: (*World).languageDied, runtime: Node},
		Crab:      {radius: 38, health: 80, speed: 270, sight: 560, think: (*World).crabThinks, died: (*World).languageDied, runtime: Rust},
		Snake:     {radius: 30, health: 90, speed: 225, sight: 480, think: (*World).pythonThinks, died: (*World).languageDied, runtime: Python},
		Elephant:  {radius: 52, health: 130, speed: 165, sight: 420, think: (*World).elephantThinks, died: (*World).elephantDied, runtime: PHP},

		Pod: {radius: 38, health: 65, speed: 185, sight: 620, think: (*World).podThinks, died: (*World).podDied},
		Bug: {radius: 20, health: 1, speed: 265, sight: 800, think: (*World).bugThinks, died: (*World).bugDied},
	}[kind]
}

// Radius is also what clients let bullets hit.
func (k BeastKind) Radius() float64 { return statsOf(k).radius }

const (
	daemons       = 5
	daemonsPerTwo = 1 // more daemons for every two players
	maxDaemons    = 11
	newBeastEach  = 4 * rules.TickRate

	daemonBite, daemonBiteEvery   = 12, 42
	crawlerBite, crawlerBiteEvery = 6, 30
	paintEvery                    = 50
	// Daemons know where the crown is.
	crownKnown = 1300
	pageEvery  = 5 * rules.TickRate
	honkEvery  = 4 * rules.TickRate
	reach      = 14 // between two bodies, to bite
)

// Beast is a creature that the server moves.
type Beast struct {
	Kind BeastKind
	Aim  float64

	wait   int         // until it can bite or shoot again
	bored  int         // until it wants to go somewhere else
	goal   rules.Place // when it has nobody to chase
	noises int
	loot   []Item // that it took, and gives back when it dies
	reborn bool

	cluster *Cluster // of a pod
	host    *Seat    // of a bug
}

// newBeast adds a creature that stays until somebody kills it.
func (w *World) newBeast(kind BeastKind, at rules.Place) { w.spawnBeast(&Beast{Kind: kind}, at, 0) }

// spawnBeast adds a creature that leaves again after some ticks, if that is not 0.
func (w *World) spawnBeast(b *Beast, at rules.Place, lifetime int) {
	b.goal = at
	w.later(func() {
		stats := statsOf(b.Kind)
		trail := Trail{}
		for i := range trail {
			trail[i] = at
		}
		e := ecs.NewMap6[Thing, rules.Place, Body, Health, Trail, Beast](w.ecs).NewEntity(
			w.newThing(), &at, &Body{stats.radius}, &Health{stats.health, stats.health}, &trail, b)
		w.mind.Add(e, &Mind{stats.think})
		w.onDeath.Add(e, &OnDeath{stats.died})
		if stats.shot != nil {
			w.onShot.Add(e, &OnShot{stats.shot})
		}
		if lifetime > 0 {
			w.lifetime.Add(e, &Lifetime{lifetime})
		}
	})
}

func (w *World) beastGone(self ecs.Entity, _ Blame) {
	w.happen(Squeal, *w.place.Get(self))
	w.remove(self)
}

// prey is the nearest player that a creature notices.
func (w *World) prey(at rules.Place, sight float64) (prey *Seat, distance float64) {
	distance = sight
	for _, s := range w.seats {
		if !w.alive(s) || w.hidden(s) || w.disguised(s) || w.hands.Get(s.entity).Protected {
			continue
		}
		if d := at.Distance(*w.place.Get(s.entity)); d < distance {
			prey, distance = s, d
		}
	}
	return prey, distance
}

// walk moves a creature towards a place, or away from it with a negative pace.
func (w *World) walk(self ecs.Entity, to rules.Place, pace float64) {
	at, b := w.place.Get(self), w.beast.Get(self)
	stats := statsOf(b.Kind)
	d := at.Distance(to)
	if d < 1 {
		return
	}
	step := stats.speed / rules.TickRate * pace
	want := rules.Place{X: at.X + (to.X-at.X)/d*step, Y: at.Y + (to.Y-at.Y)/d*step}
	b.Aim = math.Atan2(want.Y-at.Y, want.X-at.X)
	next := w.Map.PushOut(want, stats.radius)
	if next.Distance(*at) < math.Abs(step)/3 {
		// Stuck in front of something round: go around it.
		side := rules.Place{X: at.X - (want.Y - at.Y), Y: at.Y + (want.X - at.X)}
		next = w.Map.PushOut(side, stats.radius)
	}
	*at = next
}

// wander strolls from place to place.
func (w *World) wander(self ecs.Entity) {
	at, b := *w.place.Get(self), w.beast.Get(self)
	b.bored--
	if b.bored <= 0 || at.Distance(b.goal) < 30 {
		b.bored = 3*rules.TickRate + w.rng.IntN(4*rules.TickRate)
		sin, cos := math.Sincos(w.rng.Float64() * 2 * math.Pi)
		b.goal = w.Map.PushOut(rules.Place{X: at.X + cos*500, Y: at.Y + sin*500}, 60)
	}
	w.walk(self, b.goal, 0.4)
}

// bite hurts the prey if it is close enough, else runs after it.
func (w *World) bite(self ecs.Entity, prey *Seat, distance float64, damage, every int, cause Cause) {
	b := w.beast.Get(self)
	b.wait = max(0, b.wait-1)
	if distance > w.body.Get(self).Radius+rules.PlayerRadius+reach {
		w.walk(self, *w.place.Get(prey.entity), 1)
		return
	}
	at, target := *w.place.Get(self), *w.place.Get(prey.entity)
	b.Aim = math.Atan2(target.Y-at.Y, target.X-at.X)
	if b.wait == 0 {
		b.wait = every
		w.happen(Bite, target)
		w.hurt(prey.entity, damage, Blame{Cause: cause})
	}
}

// Daemons hunt who they see. A player with the crown they find from far away.
func (w *World) daemonThinks(self ecs.Entity) {
	at := *w.place.Get(self)
	prey, distance := w.prey(at, statsOf(Daemon).sight)
	if king := w.seat(w.leader); w.alive(king) {
		if d := at.Distance(*w.place.Get(king.entity)); d < crownKnown && (prey == nil || d < 2*distance) {
			prey, distance = king, d
			if b := w.beast.Get(self); b.noises == 0 {
				b.noises = pageEvery
				w.happen(Paged, at)
			}
		}
	}
	b := w.beast.Get(self)
	b.noises = max(0, b.noises-1)
	if prey == nil {
		w.wander(self)
		return
	}
	w.bite(self, prey, distance, daemonBite, daemonBiteEvery, ByDaemon)
}

func (w *World) daemonDied(self ecs.Entity, by Blame) {
	if w.chance(0.5) {
		w.dropItem(*w.place.Get(self), Item{Kind: MedkitItem})
	}
	w.beastGone(self, by)
}

func (w *World) crawlerThinks(self ecs.Entity) {
	at := *w.place.Get(self)
	if prey, distance := w.prey(at, statsOf(Crawler).sight); prey != nil {
		w.bite(self, prey, distance, crawlerBite, crawlerBiteEvery, ByCrawler)
		return
	}
	w.wander(self)
}

// The clown keeps its distance and paints everybody, which ends all hiding.
func (w *World) clownThinks(self ecs.Entity) {
	at, b := *w.place.Get(self), w.beast.Get(self)
	b.wait = max(0, b.wait-1)
	b.noises--
	if b.noises <= 0 {
		b.noises = honkEvery + w.rng.IntN(honkEvery)
		w.happen(Honk, at)
	}
	prey, distance := w.prey(at, statsOf(Clown).sight)
	if prey == nil {
		w.wander(self)
		return
	}
	target := *w.place.Get(prey.entity)
	switch {
	case distance > 380:
		w.walk(self, target, 1)
	case distance < 220:
		w.walk(self, target, -1)
	default: // stands and paints
	}
	b.Aim = math.Atan2(target.Y-at.Y, target.X-at.X)
	if b.wait == 0 {
		b.wait = paintEvery
		for range 3 {
			w.shoot(self, at, b.Aim+(w.rng.Float64()-0.5)*0.5, rules.PaintGun, Blame{Cause: ByClown, Gun: rules.PaintGun}, 0)
		}
	}
}

// A clown goes with a bang, and everybody near gets some colour.
func (w *World) clownDied(self ecs.Entity, by Blame) {
	at := *w.place.Get(self)
	for i := range 14 {
		angle := 2 * math.Pi * float64(i) / 14
		w.shoot(self, at, angle, rules.PaintGun, Blame{Cause: ByClown, Gun: rules.PaintGun}, 0)
	}
	w.dropLoot(at, []Item{gunItem(rules.PaintGun), {Kind: MedkitItem}, {Kind: AmmoItem}})
	w.beastGone(self, by)
}

func (w *World) newRunaway(at rules.Place) {
	w.happen(Squeal, at)
	w.newBeast(Runaway, at)
}

func (w *World) runawayThinks(self ecs.Entity) {
	at := *w.place.Get(self)
	if hunter, _ := w.prey(at, statsOf(w.beast.Get(self).Kind).sight); hunter != nil {
		w.walk(self, *w.place.Get(hunter.entity), -1)
		return
	}
	w.wander(self)
}

func (w *World) runawayDied(self ecs.Entity, _ Blame) {
	at := *w.place.Get(self)
	best := []rules.GunKind{rules.AWP, rules.Bazooka, rules.Gatling}
	w.happen(CrateBroke, at)
	w.dropLoot(at, []Item{gunItem(best[w.rng.IntN(len(best))]), {Kind: MedkitItem}, {Kind: BoxItem}})
	w.remove(self)
}

// populate keeps the world full. Seed 0 stays empty, for measurements.
func (w *World) populate(first bool) {
	if len(w.Map.Spots) == 0 {
		return
	}
	if first {
		for range crates {
			w.placeCrate(true)
		}
		for range signs {
			w.newSign(w.freePlace(signRadius))
		}
	}
	standing := w.crates.Query()
	missingCrates := standing.Count() < crates
	standing.Close()
	if missingCrates && w.tick%newCrateEvery == 0 {
		w.placeCrate(false)
	}
	if !first && w.tick%newBeastEach != 0 {
		return
	}
	var living [beastKinds]int
	for q := w.beasts.Query(); q.Next(); {
		_, _, b, _ := q.Get()
		living[b.Kind]++
	}
	missing := min(daemons+len(w.seats)/2*daemonsPerTwo, maxDaemons) - living[Daemon]
	if !first {
		missing = min(missing, 1)
	}
	for range missing {
		w.newBeast(Daemon, w.freePlace(60))
	}
	for range languages {
		w.addLanguage(&living)
		if !first {
			break
		}
	}
	if living[Clown] == 0 {
		w.newBeast(Clown, w.freePlace(60))
	}
	for range bugs - living[Bug] {
		if first || w.chance(newBugShare) {
			w.newBeast(Bug, w.freePlace(60))
		}
	}
	w.flush()
}
