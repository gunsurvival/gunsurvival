package game

import (
	"math"

	"github.com/mlange-42/ark/ecs"

	"github.com/gunsurvival/gunsurvival/server/internal/law"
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

	name   string
	damage int // of a bite
	every  int // ticks between two of them
}

// statsOf is a function because the minds in it refer back to it.
func statsOf(kind BeastKind) beastStats {
	return [beastKinds]beastStats{
		Daemon:  {name: "daemon", damage: daemonBite, every: daemonBiteEvery, radius: 34, health: 60, speed: 255, sight: 520, think: (*World).daemonThinks, died: (*World).daemonDied},
		Crawler: {name: "crawler", damage: crawlerBite, every: crawlerBiteEvery, radius: 24, health: 20, speed: 285, sight: 600, think: (*World).crawlerThinks, died: (*World).beastGone},
		Clown:   {name: "clown", every: paintEvery, radius: 40, health: 110, speed: 170, sight: 620, think: (*World).clownThinks, died: (*World).clownDied},
		Runaway: {name: "runaway", radius: rules.CrateRadius, health: 75, speed: 315, sight: 700, think: (*World).runawayThinks, died: (*World).runawayDied},

		Gopher:    {name: "gopher", radius: 36, health: 40, speed: 190, sight: 380, think: (*World).runawayThinks, died: (*World).languageDied, shot: (*World).gopherShot},
		Goroutine: {name: "goroutine", radius: 22, health: 20, speed: 330, sight: 700, think: (*World).runawayThinks, died: (*World).languageDied},
		Cup:       {name: "java", radius: 44, health: 170, speed: 125, think: (*World).javaThinks, died: (*World).languageDied, runtime: Java},
		Package:   {name: "node", radius: 44, health: 120, speed: 150, think: (*World).nodeThinks, died: (*World).languageDied, runtime: Node},
		Crab:      {name: "crab", damage: crabPinch, every: crabPinchEvery, radius: 38, health: 80, speed: 270, sight: 560, think: (*World).crabThinks, died: (*World).languageDied, runtime: Rust},
		Snake:     {name: pythonWord, damage: pythonBite, every: pythonBiteEvery, radius: 30, health: 90, speed: 225, sight: 480, think: (*World).pythonThinks, died: (*World).languageDied, runtime: Python},
		Elephant:  {name: "elephant", damage: elephantHit, every: elephantHitEvery, radius: 52, health: 130, speed: 165, sight: 420, think: (*World).elephantThinks, died: (*World).elephantDied, runtime: PHP},

		Pod: {name: "pod", every: podShoots, radius: 38, health: 65, speed: 185, sight: 620, think: (*World).podThinks, died: (*World).podDied},
		Bug: {name: "bug", radius: 20, health: 1, speed: 265, sight: 800, think: (*World).bugThinks, died: (*World).bugDied},
	}[kind]
}

// stats of a kind of creature, with what laws made of it.
func (w *World) stats(kind BeastKind) beastStats {
	c := &w.book.Creatures[kind]
	s := beastStats{think: (*World).mindful, died: (*World).creatureDied}
	if kind < beastKinds {
		s = statsOf(kind)
		if c.Mind != "" {
			s.think = (*World).mindful
		}
	}
	s.radius, s.health, s.speed, s.sight, s.damage, s.every = c.Radius, c.Health, c.Speed, c.Sight, c.Damage, c.Every
	return s
}

// Radius is also what clients let bullets hit, unless a law says otherwise.
func (k BeastKind) Radius() float64 { return statsOf(k).radius }

const (
	daemons       = 3
	daemonsPerTwo = 1 // more daemons for every two players
	maxDaemons    = 7
	newBeastEach  = 4 * rules.TickRate

	daemonBite, daemonBiteEvery   = 12, 42
	crawlerBite, crawlerBiteEvery = 6, 30
	paintEvery                    = 50
	// Daemons know where the crown is.
	crownKnown = 1300
	pageEvery  = 5 * rules.TickRate
	honkEvery  = 4 * rules.TickRate
	reach      = 14 // between two bodies, to bite

	spreadShare = 0.8 // of their size that two creatures keep between them
	spreadStep  = 1.5 // units per tick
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
	owner   *Seat    // whom a law gave it to
	target  *Seat    // whom a law sent it after
	mind    string   // that a law gave this one
	ref     *ref     // what a law calls it
}

// newBeast adds a creature that stays until somebody kills it.
func (w *World) newBeast(kind BeastKind, at rules.Place) { w.spawnBeast(&Beast{Kind: kind}, at, 0) }

// spawnBeast adds a creature that leaves again after some ticks, if that is not 0.
func (w *World) spawnBeast(b *Beast, at rules.Place, lifetime int) {
	b.goal = at
	w.later(func() {
		stats := w.stats(b.Kind)
		trail := Trail{}
		for i := range trail {
			trail[i] = at
		}
		e := ecs.NewMap7[Thing, rules.Place, Body, Health, Trail, Beast, Custom](w.ecs).NewEntity(
			b.ref.thing(w), &at, &Body{stats.radius}, &Health{stats.health, stats.health}, &trail, b, newCustom())
		w.mind.Add(e, &Mind{stats.think})
		w.onDeath.Add(e, &OnDeath{stats.died})
		if stats.shot != nil {
			w.onShot.Add(e, &OnShot{stats.shot})
		}
		if lifetime > 0 {
			w.lifetime.Add(e, &Lifetime{lifetime})
		}
		b.ref.born(e)
	})
}

func (w *World) beastGone(self ecs.Entity, _ Blame) {
	w.happen(Squeal, *w.place.Get(self))
	w.remove(self)
}

// prey is the nearest player that a creature notices.
func (w *World) prey(at rules.Place, sight float64) (prey *Seat, distance float64) {
	return w.preyFor(nil, at, sight)
}

// preyFor leaves out whoever the creature belongs to, and their team.
func (w *World) preyFor(owner *Seat, at rules.Place, sight float64) (prey *Seat, distance float64) {
	distance = sight
	for _, s := range w.seats {
		if !w.alive(s) || s == owner || w.friends(owner, s) || w.hidden(s) || w.disguised(s) || w.hands.Get(s.entity).Protected {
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
	stats := w.stats(b.Kind)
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

// spread pushes creatures apart that stand in each other, or a pack becomes one heap. Those that a law
// put somewhere to stay there do stay.
func (w *World) spread() {
	if w.stop.left > 0 {
		return
	}
	type body struct {
		at     *rules.Place
		radius float64
	}
	var all []body
	for q := w.beasts.Query(); q.Next(); {
		_, at, b, _ := q.Get()
		mind := b.mind
		if mind == "" {
			mind = w.book.Creatures[b.Kind].Mind
		}
		if mind != law.MindStill {
			all = append(all, body{at, w.body.Get(q.Entity()).Radius})
		}
	}
	for i, a := range all {
		for j, b := range all[:i] {
			dx, dy := a.at.X-b.at.X, a.at.Y-b.at.Y
			gap, near := math.Hypot(dx, dy), spreadShare*(a.radius+b.radius)
			if gap >= near {
				continue
			}
			if gap < 1 {
				dy, dx = math.Sincos(float64(i*7 + j))
				gap = 1
			}
			push := min(spreadStep, (near-gap)/2) / gap
			*a.at = w.Map.PushOut(rules.Place{X: a.at.X + dx*push, Y: a.at.Y + dy*push}, a.radius)
			*b.at = w.Map.PushOut(rules.Place{X: b.at.X - dx*push, Y: b.at.Y - dy*push}, b.radius)
		}
	}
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
func (w *World) bite(self ecs.Entity, prey *Seat, distance float64, cause Cause) {
	b := w.beast.Get(self)
	stats := w.stats(b.Kind)
	b.wait = max(0, b.wait-1)
	if distance > w.body.Get(self).Radius+rules.PlayerRadius+reach {
		w.walk(self, *w.place.Get(prey.entity), 1)
		return
	}
	at, target := *w.place.Get(self), *w.place.Get(prey.entity)
	b.Aim = math.Atan2(target.Y-at.Y, target.X-at.X)
	if b.wait == 0 {
		b.wait = stats.every
		w.happen(Bite, target)
		w.hurt(prey.entity, stats.damage, Blame{Cause: cause})
	}
}

// Daemons hunt who they see. A player with the crown they find from far away.
func (w *World) daemonThinks(self ecs.Entity) {
	at := *w.place.Get(self)
	prey, distance := w.prey(at, w.stats(Daemon).sight)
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
	w.bite(self, prey, distance, ByDaemon)
}

func (w *World) daemonDied(self ecs.Entity, by Blame) {
	if w.chance(0.5) {
		w.dropItem(*w.place.Get(self), Item{Kind: MedkitItem})
	}
	w.beastGone(self, by)
}

func (w *World) crawlerThinks(self ecs.Entity) {
	at := *w.place.Get(self)
	if prey, distance := w.prey(at, w.stats(Crawler).sight); prey != nil {
		w.bite(self, prey, distance, ByCrawler)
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
	prey, distance := w.prey(at, w.stats(Clown).sight)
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
			w.shoot(self, at, b.Aim+(w.rng.Float64()-0.5)*0.5, rules.PaintGun, Blame{Cause: ByClown, Gun: rules.PaintGun})
		}
	}
}

// A clown goes with a bang, and everybody near gets some colour.
func (w *World) clownDied(self ecs.Entity, by Blame) {
	at := *w.place.Get(self)
	for i := range 14 {
		angle := 2 * math.Pi * float64(i) / 14
		w.shoot(self, at, angle, rules.PaintGun, Blame{Cause: ByClown, Gun: rules.PaintGun})
	}
	w.dropLoot(at, []Item{w.gunItem(rules.PaintGun), {Kind: MedkitItem}, {Kind: AmmoItem}})
	w.beastGone(self, by)
}

func (w *World) newRunaway(at rules.Place) {
	w.happen(Squeal, at)
	w.newBeast(Runaway, at)
}

func (w *World) runawayThinks(self ecs.Entity) {
	at := *w.place.Get(self)
	if hunter, _ := w.prey(at, w.stats(w.beast.Get(self).Kind).sight); hunter != nil {
		w.walk(self, *w.place.Get(hunter.entity), -1)
		return
	}
	w.wander(self)
}

func (w *World) runawayDied(self ecs.Entity, _ Blame) {
	at := *w.place.Get(self)
	best := []rules.GunKind{rules.AWP, rules.Bazooka, rules.Gatling}
	w.happen(CrateBroke, at)
	w.dropLoot(at, []Item{w.gunItem(best[w.rng.IntN(len(best))]), {Kind: MedkitItem}, {Kind: BoxItem}})
	w.remove(self)
}

// populate keeps the world full. Seed 0 stays empty, for measurements.
func (w *World) populate(first bool) {
	if len(w.Map.Spots) == 0 {
		return
	}
	if first {
		for range w.book.World.Crates {
			w.placeCrate(true)
		}
		for range signs {
			w.newSign(w.freePlace(signRadius))
		}
	}
	standing := w.crates.Query()
	missingCrates := standing.Count() < w.book.World.Crates
	standing.Close()
	if missingCrates && w.tick%newCrateEvery == 0 {
		w.placeCrate(false)
	}
	if !first && w.tick%newBeastEach != 0 {
		return
	}
	var living [law.MaxCreatures]int
	for q := w.beasts.Query(); q.Next(); {
		_, _, b, _ := q.Get()
		living[b.Kind]++
	}
	missing := min(daemons+len(w.seats)/2*daemonsPerTwo, maxDaemons) - living[Daemon]
	if want := w.book.Creatures[Daemon].Count; want >= 0 {
		missing = want - living[Daemon]
	}
	if !first {
		missing = min(missing, 1)
	}
	for range missing {
		w.newBeast(Daemon, w.freePlace(60))
	}
	for range w.book.World.Languages {
		w.addLanguage(&living)
		if !first {
			break
		}
	}
	if living[Clown] == 0 && w.book.Creatures[Clown].Count != 0 {
		w.newBeast(Clown, w.freePlace(60))
	}
	for range bugs - living[Bug] {
		if w.book.Creatures[Bug].Count == 0 {
			break
		}
		if first || w.chance(newBugShare) {
			w.newBeast(Bug, w.freePlace(60))
		}
	}
	w.flush()
}
