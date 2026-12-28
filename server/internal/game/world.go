// Package game is the simulation. It knows nothing about networking, clocks or
// goroutines: the same inputs always produce the same world.
package game

import (
	"math"
	"slices"
)

const (
	TickRate     = 30
	Width        = 2000
	Height       = 2000
	PlayerRadius = 24
	PlayerSpeed  = 300 // units per second
)

type PlayerID uint32

type Input struct {
	MoveX, MoveY float64
	Aim          float64
}

type Player struct {
	ID    PlayerID
	X, Y  float64
	input Input
}

func (p Player) Aim() float64 { return p.input.Aim }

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
	w.players = append(w.players, &Player{ID: w.nextID, X: Width / 2, Y: Height / 2})
	return w.nextID
}

func (w *World) RemovePlayer(id PlayerID) {
	w.players = slices.DeleteFunc(w.players, func(p *Player) bool { return p.ID == id })
}

// SetInput replaces the player's input. Inputs come from untrusted clients, so
// non-finite numbers are ignored and the movement vector is capped at length 1.
func (w *World) SetInput(id PlayerID, in Input) {
	if !finite(in.MoveX) || !finite(in.MoveY) || !finite(in.Aim) {
		return
	}
	if l := math.Hypot(in.MoveX, in.MoveY); l > 1 {
		in.MoveX /= l
		in.MoveY /= l
	}
	for _, p := range w.players {
		if p.ID == id {
			p.input = in
			return
		}
	}
}

// Step advances the world by one tick.
func (w *World) Step() {
	const distance = float64(PlayerSpeed) / TickRate
	w.tick++
	for _, p := range w.players {
		p.X = clamp(p.X+p.input.MoveX*distance, PlayerRadius, Width-PlayerRadius)
		p.Y = clamp(p.Y+p.input.MoveY*distance, PlayerRadius, Height-PlayerRadius)
	}
}

func finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

func clamp(v, lo, hi float64) float64 { return max(lo, min(v, hi)) }
