// Package game is the simulation. It knows nothing about networking, clocks or
// goroutines: the same inputs always produce the same world.
package game

import (
	"math"
	"slices"
)

const (
	TickRate     = 60
	Width        = 2000
	Height       = 2000
	PlayerRadius = 40
	PlayerSpeed  = 300 // units per second

	// maxSavedMoves is how many moves a player may catch up on after their
	// inputs arrived late: a quarter of a second.
	maxSavedMoves = TickRate / 4
)

type PlayerID uint32

// Input is what a player did during one tick.
type Input struct {
	Seq          uint32
	MoveX, MoveY float64
	Aim          float64
}

type Player struct {
	ID   PlayerID
	X, Y float64
	Aim  float64
	// InputSeq is the last input that the position includes.
	InputSeq uint32
	// savedMoves goes up by one per tick and down by one per move, so sending
	// inputs faster than the tick rate does not make a player faster.
	savedMoves int
}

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
	w.players = slices.DeleteFunc(w.players, func(p *Player) bool { return p.ID == id })
}

// ApplyInput moves the player by one tick. A player moves only through inputs,
// never between them, so a client that replays its inputs gets the same result.
//
// Inputs come from untrusted clients: non-finite numbers are ignored and the
// movement vector is capped at length 1.
func (w *World) ApplyInput(id PlayerID, in Input) {
	if !finite(in.MoveX) || !finite(in.MoveY) || !finite(in.Aim) {
		return
	}
	i := slices.IndexFunc(w.players, func(p *Player) bool { return p.ID == id })
	if i < 0 {
		return
	}
	p := w.players[i]
	p.InputSeq = in.Seq
	p.Aim = in.Aim
	if p.savedMoves == 0 {
		return
	}
	p.savedMoves--

	const distance = float64(PlayerSpeed) / TickRate
	length := max(1, math.Hypot(in.MoveX, in.MoveY))
	p.X = clamp(p.X+in.MoveX/length*distance, PlayerRadius, Width-PlayerRadius)
	p.Y = clamp(p.Y+in.MoveY/length*distance, PlayerRadius, Height-PlayerRadius)
}

// Step advances the world by one tick.
func (w *World) Step() {
	w.tick++
	for _, p := range w.players {
		p.savedMoves = min(p.savedMoves+1, maxSavedMoves)
	}
}

func finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

func clamp(v, lo, hi float64) float64 { return max(lo, min(v, hi)) }
