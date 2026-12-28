// Package game is the simulation: everything that only the server decides, around the
// rules that clients share. It knows nothing about networking, clocks or goroutines: the
// same seed and inputs always produce the same world.
package game

import (
	"cmp"
	"math"
	"math/rand/v2"
	"slices"

	"github.com/gunsurvival/gunsurvival/server/internal/rules"
)

// World is not safe for concurrent use.
type World struct {
	Map  *rules.Map
	Seed uint32

	rng        *rand.Rand
	tick       uint32    // the one being played: Apply for everyone, then Step
	players    []*Player // ordered by ID, so iteration is deterministic
	bullets    []*Bullet // ordered by ID
	nextBullet BulletID
}

// NewWorld has the map of that seed. See [rules.NewMap] for seed 0.
func NewWorld(seed uint32) *World {
	return &World{
		Map: rules.NewMap(seed), Seed: seed,
		rng:  rand.New(rand.NewPCG(uint64(seed), 1)), //nolint:gosec // where to spawn is no secret
		tick: 1,
	}
}

func (w *World) Players() []*Player { return w.players }

func (w *World) Bullets() []*Bullet { return w.bullets }

// AddPlayer puts a new player in the world. Does nothing if id is taken.
func (w *World) AddPlayer(id PlayerID) {
	i, taken := w.find(id)
	if taken {
		return
	}
	p := &Player{ID: id}
	w.spawn(p)
	w.players = slices.Insert(w.players, i, p)
}

func (w *World) RemovePlayer(id PlayerID) {
	if i, ok := w.find(id); ok {
		w.players = slices.Delete(w.players, i, i+1)
	}
}

// Apply plays what the player did in one tick. A player moves only through inputs,
// never between them, so a client that replays its inputs gets the same result.
// Inputs come from untrusted clients: non-finite numbers are ignored and the movement
// vector is capped at length 1. The player saw the world as it was behind ticks ago.
func (w *World) Apply(id PlayerID, in rules.Input, behind int) {
	i, ok := w.find(id)
	if !ok || !finite(in.MoveX) || !finite(in.MoveY) || !finite(in.Aim) {
		return
	}
	if p := w.players[i]; p.Step(in, w.Map) {
		w.shoot(p, behind)
	}
}

// Step advances everything but the players' own actions by one tick.
func (w *World) Step() {
	for _, p := range w.players {
		w.countDown(p)
		p.remember(w.tick)
	}
	w.stepBullets()
	w.tick++
}

func (w *World) countDown(p *Player) {
	if p.timer == 0 {
		return
	}
	p.timer--
	switch {
	case p.timer > 0:
	case p.Health == 0:
		w.spawn(p)
	default:
		p.Protected = false
	}
}

func (w *World) find(id PlayerID) (int, bool) {
	return slices.BinarySearchFunc(w.players, id, func(p *Player, id PlayerID) int {
		return cmp.Compare(p.ID, id)
	})
}

func finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }
