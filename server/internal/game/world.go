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
	tick    uint32
	nextID  PlayerID
	players []*Player // ordered by ID, so iteration is deterministic
}

func NewWorld() *World { return &World{} }

func (w *World) Tick() uint32 { return w.tick }

func (w *World) Players() []*Player { return w.players }

func (w *World) AddPlayer() PlayerID {
	w.nextID++
	w.players = append(w.players, &Player{
		ID: w.nextID, X: Width / 2, Y: Height / 2, savedMoves: maxSavedMoves,
	})
	return w.nextID
}

func (w *World) RemovePlayer(id PlayerID) {
	if i, ok := w.find(id); ok {
		w.players = slices.Delete(w.players, i, i+1)
	}
}

// ApplyInput moves the player by one tick. A player moves only through inputs,
// never between them, so a client that replays its inputs gets the same result.
//
// Inputs come from untrusted clients: non-finite numbers are ignored and the
// movement vector is capped at length 1.
func (w *World) ApplyInput(id PlayerID, in Input) {
	if i, ok := w.find(id); ok && in.valid() {
		w.players[i].apply(in)
	}
}

// Step advances the world by one tick.
func (w *World) Step() {
	w.tick++
	for _, p := range w.players {
		p.savedMoves = min(p.savedMoves+1, maxSavedMoves)
	}
}

func (w *World) find(id PlayerID) (int, bool) {
	return slices.BinarySearchFunc(w.players, id, func(p *Player, id PlayerID) int {
		return cmp.Compare(p.ID, id)
	})
}
