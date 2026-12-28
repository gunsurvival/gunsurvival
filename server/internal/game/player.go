package game

import "math"

const (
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

func (in Input) valid() bool {
	return finite(in.MoveX) && finite(in.MoveY) && finite(in.Aim)
}

func (p *Player) apply(in Input) {
	p.InputSeq = in.Seq
	p.Aim = in.Aim
	if p.savedMoves == 0 {
		return
	}
	p.savedMoves--
	p.X, p.Y = move(p.X, p.Y, in)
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
