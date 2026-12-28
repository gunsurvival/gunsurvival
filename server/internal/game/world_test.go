package game

import (
	"math"
	"testing"
)

func TestDiagonalIsNotFaster(t *testing.T) {
	t.Parallel()
	w := NewWorld()
	id := w.AddPlayer()
	w.SetInput(id, Input{MoveX: 50, MoveY: 50})
	for range TickRate {
		w.Step()
	}
	p := w.Players()[0]
	if d := math.Hypot(p.X-Width/2, p.Y-Height/2); math.Abs(d-PlayerSpeed) > 1e-6 {
		t.Fatalf("moved %v in one second, want %v", d, PlayerSpeed)
	}
}

func TestPlayerStaysInsideWorld(t *testing.T) {
	t.Parallel()
	w := NewWorld()
	id := w.AddPlayer()
	w.SetInput(id, Input{MoveX: -1})
	for range 60 * TickRate {
		w.Step()
	}
	if x := w.Players()[0].X; x != PlayerRadius {
		t.Fatalf("x = %v, want %v", x, PlayerRadius)
	}
}

func TestNonFiniteInputIsIgnored(t *testing.T) {
	t.Parallel()
	w := NewWorld()
	id := w.AddPlayer()
	w.SetInput(id, Input{MoveX: math.NaN()})
	w.SetInput(id, Input{MoveY: math.Inf(1)})
	w.SetInput(id, Input{Aim: math.NaN()})
	w.Step()
	if p := w.Players()[0]; p.X != Width/2 || p.Y != Height/2 || p.Aim() != 0 {
		t.Fatalf("player changed: %+v", p)
	}
}
