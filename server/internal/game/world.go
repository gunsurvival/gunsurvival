// Package game is the simulation: everything that only the server decides, around the
// rules that clients share. It knows nothing about networking, clocks or goroutines: the
// same seed and inputs always produce the same world.
//
// It is an entity component system on Ark. components.go has the vocabulary, each kind of
// thing has a file with what it is made of and how it reacts, and World.Step runs the
// systems in a fixed order.
//
// Entities may not be added or removed while a query runs, and doing so moves the
// components of others in memory. So systems and reactions leave both to World.later.
package game

import (
	"math"
	"math/rand/v2"

	"github.com/mlange-42/ark/ecs"

	"github.com/gunsurvival/gunsurvival/server/internal/rules"
)

// World is not safe for concurrent use.
type World struct {
	stores
	filters
	legislation

	Map  *rules.Map
	Seed uint32
	// WishPrice is in points, 0 if there are no wishes.
	WishPrice int

	ecs    *ecs.World
	gone   ecs.Entity // see newGone
	rng    *rand.Rand
	tick   uint32  // the one being played: Apply for everyone, then Step
	lastID uint32  // of a Thing
	seats  []*Seat // ordered by player, so iteration is deterministic
	leader PlayerID
	wanted PlayerID // see want
	queue  []func()
	news   []News
	halted int // ticks left, see Halt
	stop   timeStop

	rosterChanged bool
	schedule      schedule
	warnings      []Warning // to tell everybody
}

// NewWorld has the map of that seed. See [rules.NewMap] for seed 0.
func NewWorld(seed uint32) *World {
	entities := ecs.NewWorld()
	w := &World{
		stores: newStores(entities), filters: newFilters(entities),
		Map: rules.NewMap(seed), Seed: seed,
		ecs:  entities,
		gone: newGone(entities),
		rng:  rand.New(rand.NewPCG(uint64(seed), 1)), //nolint:gosec // nothing secret comes from it
		tick: 1,
	}
	w.base = BaseBook()
	w.book = w.base
	w.populate(true)
	w.layOutCrates()
	return w
}

// Step advances everything but the players' own actions by one tick.
func (w *World) Step() {
	if w.halted > 0 {
		w.stayHalted()
		w.tick++
		return
	}
	for _, system := range []func(){
		w.think,
		w.spread,
		w.runLaws,
		w.askLaws,
		w.followZones,
		w.stepPlayers,
		w.touch,
		w.remember,
		w.stepBullets,
		w.age,
		w.mischief,
		w.passTime,
		func() { w.populate(false) },
	} {
		system()
		w.flush()
	}
	w.layOutCrates()
	w.tick++
}

// Halt stops the whole world for a while, or ends that with 0 ticks. No runtime helps. What flies is gone,
// or it would hit somebody who could not get out of the way.
func (w *World) Halt(ticks int) {
	w.halted = ticks
	w.startTime()
	if w.schedule.at > 0 && ticks > 0 {
		w.schedule.at += uint32(ticks) //nolint:gosec // small
	}
	for q := w.bullets.Query(); q.Next(); {
		w.remove(q.Entity())
	}
	w.flush()
	w.freeze()
}

// Halted is how many ticks the world still stands.
func (w *World) Halted() int { return w.halted }

func (w *World) stayHalted() {
	w.halted--
	w.freeze() // also those who came in the meantime, and in the end nobody
	w.remember()
}

// later runs f as soon as no query is running.
func (w *World) later(f func()) { w.queue = append(w.queue, f) }

func (w *World) flush() {
	for len(w.queue) > 0 {
		queue := w.queue
		w.queue = nil
		for _, f := range queue {
			f()
		}
	}
}

// remove is for reactions. Removing something twice is fine.
func (w *World) remove(e ecs.Entity) {
	w.later(func() {
		if w.ecs.Alive(e) {
			w.ecs.RemoveEntity(e) //nolint:forbidigo // this is where it waits
		}
	})
}

func (w *World) newThing() *Thing {
	w.lastID++
	return &Thing{ID: w.lastID}
}

func (w *World) think() {
	if w.schedule.stopped > 0 {
		return
	}
	var minds []ecs.Entity
	for q := w.minds.Query(); q.Next(); {
		minds = append(minds, q.Entity())
	}
	for _, e := range minds {
		if !w.standsStill(e) {
			w.mind.Get(e).Think(w, e)
		}
	}
}

func (w *World) touch() {
	type contact struct{ thing, player ecs.Entity }
	var contacts []contact
	for q := w.touchables.Query(); q.Next(); {
		at, body, _ := q.Get()
		for _, s := range w.seats {
			if w.alive(s) && w.place.Get(s.entity).Distance(*at) < body.Radius+w.body.Get(s.entity).Radius {
				contacts = append(contacts, contact{q.Entity(), s.entity})
			}
		}
	}
	for _, c := range contacts {
		w.onTouch.Get(c.thing).React(w, c.thing, c.player)
	}
	for _, s := range w.seats {
		if s.entity != (ecs.Entity{}) {
			w.player.Get(s.entity).using = false // a key press is for what lies here now
		}
	}
}

func (w *World) remember() {
	for q := w.trails.Query(); q.Next(); {
		at, trail := q.Get()
		trail.remember(w.tick, *at)
	}
}

func (w *World) age() {
	for q := w.mortals.Query(); q.Next(); {
		life := q.Get()
		life.Ticks--
		if life.Ticks <= 0 {
			e := q.Entity()
			w.later(func() {
				if expiry := w.onExpiry.Get(e); expiry != nil {
					expiry.React(w, e)
				}
				w.remove(e)
			})
		}
	}
}

// hurt takes health, and runs the target's own reaction to its death.
func (w *World) hurt(target ecs.Entity, damage int, by Blame) {
	health := w.health.Get(target)
	if health == nil || health.Now == 0 {
		return
	}
	if h := w.hands.Get(target); h != nil {
		if p := w.player.Get(target); h.Protected || p.root > 0 || p.safe > 0 || w.friends(w.seat(by.Player), p.seat) {
			return
		}
		if h.Boxed { // the crate takes the first hit
			h.Boxed = false
			w.happen(CrateBroke, *w.place.Get(target))
			return
		}
		if damage = w.judge("on_hit", target, int(math.Ceil(float64(damage)*w.book.World.Damage)), by); damage <= 0 {
			health.Now = min(health.Max, health.Now-damage)
			return
		}
		p := w.player.Get(target)
		p.noise = hurtNoise
		if p.runtime == Rust {
			damage = int(math.Ceil(float64(damage) * rustTakes))
		}
	} else if w.beast.Get(target) != nil {
		if damage = w.judge("on_creature_hit", target, damage, by); damage <= 0 {
			health.Now = min(health.Max, health.Now-damage)
			return
		}
	}
	health.Now = max(0, health.Now-damage)
	if health.Now > 0 || w.survives(target) {
		return
	}
	w.die(target, by)
}

// die runs what an entity does when its health is gone.
func (w *World) die(target ecs.Entity, by Blame) {
	if death := w.onDeath.Get(target); death != nil {
		react := death.React
		w.later(func() {
			if w.ecs.Alive(target) {
				if w.beast.Get(target) != nil {
					w.creatureFell(target, by)
				}
				react(w, target, by)
			}
		})
	}
}

// explode hurts everything around, less with the distance.
func (w *World) explode(at rules.Place, radius float64, damage int, by Blame) {
	w.happen(Explosion, at)
	by.Cause = ByBlast
	type victim struct {
		entity ecs.Entity
		damage int
	}
	var victims []victim
	for q := w.targets.Query(); q.Next(); {
		place, body, _ := q.Get()
		if d := max(0, place.Distance(at)-body.Radius); d < radius {
			victims = append(victims, victim{q.Entity(), int(float64(damage) * (1 - 0.7*d/radius))})
		}
	}
	for _, v := range victims {
		w.hurt(v.entity, v.damage, by)
	}
}

// layOutCrates tells the rules where solid things stand. A player who plays crate
// is as solid as one, or walking into them would tell.
func (w *World) layOutCrates() {
	w.Map.Crates = w.Map.Crates[:0]
	for q := w.crates.Query(); q.Next(); {
		_, at, _ := q.Get()
		w.Map.Crates = append(w.Map.Crates, *at)
	}
	for _, s := range w.seats {
		if w.disguised(s) {
			w.Map.Crates = append(w.Map.Crates, *w.place.Get(s.entity))
		}
	}
}

// chance is true in that share of cases.
func (w *World) chance(share float64) bool { return w.rng.Float64() < share }

// freePlace is not in anything solid, and as far from living players as a few tries find.
func (w *World) freePlace(radius float64) rules.Place {
	return w.placeFarFrom(w.toNearestPlayer, radius)
}

// safePlace is far from creatures too, so that nobody comes back into a mouth.
func (w *World) safePlace(radius float64) rules.Place {
	return w.placeFarFrom(func(at rules.Place) float64 { return min(w.toNearestPlayer(at), w.toNearestBeast(at)) }, radius)
}

func (w *World) placeFarFrom(danger func(rules.Place) float64, radius float64) rules.Place {
	if len(w.Map.Spots) == 0 {
		return rules.Place{X: w.Map.Size / 2, Y: w.Map.Size / 2}
	}
	const tries = 10
	var best rules.Place
	for farthest := -1.0; farthest < 0; {
		for range tries {
			at := rules.Place{
				X: radius + w.rng.Float64()*(w.Map.Size-2*radius),
				Y: radius + w.rng.Float64()*(w.Map.Size-2*radius),
			}
			if !w.Map.Free(at, radius) {
				continue
			}
			if d := danger(at); d > farthest {
				best, farthest = at, d
			}
		}
	}
	return best
}

func (w *World) toNearestBeast(at rules.Place) float64 {
	nearest := 2 * w.Map.Size
	for q := w.beasts.Query(); q.Next(); {
		nearest = min(nearest, at.Distance(*w.place.Get(q.Entity())))
	}
	return nearest
}

func (w *World) toNearestPlayer(at rules.Place) float64 {
	nearest := 2 * w.Map.Size
	for _, s := range w.seats {
		if w.alive(s) {
			nearest = min(nearest, at.Distance(*w.place.Get(s.entity)))
		}
	}
	return nearest
}
