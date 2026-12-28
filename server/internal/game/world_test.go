package game

import (
	"math"
	"testing"
)

// play sends in once per tick for the given number of ticks.
func play(w *World, id PlayerID, in Input, ticks int) {
	for range ticks {
		w.Step()
		w.ApplyInput(id, in)
	}
}

func TestDiagonalIsNotFaster(t *testing.T) {
	t.Parallel()
	w := NewWorld()
	play(w, w.AddPlayer(), Input{MoveX: 50, MoveY: 50}, TickRate)
	p := w.Players()[0]
	if d := math.Hypot(p.X-Width/2, p.Y-Height/2); math.Abs(d-PlayerSpeed) > 1e-6 {
		t.Fatalf("moved %v in one second, want %v", d, PlayerSpeed)
	}
}

func TestPlayerStaysInsideWorld(t *testing.T) {
	t.Parallel()
	w := NewWorld()
	play(w, w.AddPlayer(), Input{MoveX: -1}, 60*TickRate)
	if x := w.Players()[0].X; x != PlayerRadius {
		t.Fatalf("x = %v, want %v", x, PlayerRadius)
	}
}

func TestFloodingInputsIsNotFaster(t *testing.T) {
	t.Parallel()
	w := NewWorld()
	id := w.AddPlayer()
	for range TickRate {
		w.Step()
		for range 10 {
			w.ApplyInput(id, Input{MoveX: 1})
		}
	}
	const most = float64(TickRate+maxSavedMoves) * PlayerSpeed / TickRate
	if d := w.Players()[0].X - Width/2; d > most+1e-6 {
		t.Fatalf("moved %v in one second, want at most %v", d, most)
	}
}

func TestLateInputsCatchUp(t *testing.T) {
	t.Parallel()
	w := NewWorld()
	id := w.AddPlayer()
	for range 10 {
		w.Step()
	}
	for seq := range uint32(10) {
		w.ApplyInput(id, Input{Seq: seq + 1, MoveX: 1})
	}
	p := w.Players()[0]
	if d := p.X - Width/2; math.Abs(d-10*PlayerSpeed/TickRate) > 1e-6 || p.InputSeq != 10 {
		t.Fatalf("moved %v up to input %d", d, p.InputSeq)
	}
}

func TestNonFiniteInputIsIgnored(t *testing.T) {
	t.Parallel()
	w := NewWorld()
	id := w.AddPlayer()
	play(w, id, Input{MoveX: math.NaN()}, 1)
	play(w, id, Input{MoveY: math.Inf(1)}, 1)
	play(w, id, Input{Aim: math.NaN()}, 1)
	if p := w.Players()[0]; p.X != Width/2 || p.Y != Height/2 || p.Aim != 0 {
		t.Fatalf("player changed: %+v", p)
	}
}
