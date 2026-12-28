package game

import "math"

const (
	PlayerRadius = 40
	PlayerSpeed  = 300 // units per second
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
	inputs   inputBuffer
}

func (in Input) valid() bool {
	return finite(in.MoveX) && finite(in.MoveY) && finite(in.Aim)
}

// step plays the player's inputs for this tick.
func (p *Player) step() {
	p.inputs.next(func(in Input, mayMove bool) {
		p.InputSeq = in.Seq
		p.Aim = in.Aim
		if mayMove {
			p.X, p.Y = move(p.X, p.Y, in)
		}
	})
}

// move is one tick of walking. The client predicts with its own copy in
// client/src/game/move.ts; testdata/movement.json holds both to the same result.
func move(x, y float64, in Input) (newX, newY float64) {
	const distance = float64(PlayerSpeed) / TickRate
	length := max(1, math.Hypot(in.MoveX, in.MoveY))
	return clamp(x+in.MoveX/length*distance, PlayerRadius, Width-PlayerRadius),
		clamp(y+in.MoveY/length*distance, PlayerRadius, Height-PlayerRadius)
}

func finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

func clamp(v, lo, hi float64) float64 { return max(lo, min(v, hi)) }
