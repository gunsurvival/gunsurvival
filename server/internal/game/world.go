// Package game is the simulation. It knows nothing about networking, clocks or
// goroutines: the same inputs always produce the same world.
package game

import (
	"cmp"
	"slices"
)

const (
	TickRate = 60
	Width    = 2000
	Height   = 2000
)

// World is not safe for concurrent use.
type World struct {
	players []*Player // ordered by ID, so iteration is deterministic
}

func NewWorld() *World { return &World{} }

func (w *World) Players() []*Player { return w.players }

// AddPlayer puts a new player in the world. Does nothing if id is taken.
func (w *World) AddPlayer(id PlayerID) {
	if i, ok := w.find(id); !ok {
		w.players = slices.Insert(w.players, i, &Player{ID: id, X: Width / 2, Y: Height / 2})
	}
}

func (w *World) RemovePlayer(id PlayerID) {
	if i, ok := w.find(id); ok {
		w.players = slices.Delete(w.players, i, i+1)
	}
}

// Apply plays what the player did in one tick. A player moves only through inputs,
// never between them, so a client that replays its inputs gets the same result.
// Inputs come from untrusted clients: non-finite numbers are ignored and the movement
// vector is capped at length 1.
func (w *World) Apply(id PlayerID, in Input) {
	i, ok := w.find(id)
	if !ok || !in.valid() {
		return
	}
	p := w.players[i]
	p.X, p.Y = move(p.X, p.Y, in)
	p.Aim = in.Aim
}

// Step advances everything but the players by one tick. There is nothing else yet.
func (*World) Step() {}

func (w *World) find(id PlayerID) (int, bool) {
	return slices.BinarySearchFunc(w.players, id, func(p *Player, id PlayerID) int {
		return cmp.Compare(p.ID, id)
	})
}
