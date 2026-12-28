package game

import (
	"math"
	"testing"
)

const testPlayer PlayerID = 7

func newWalk() (*World, *Player) {
	w := NewWorld()
	w.AddPlayer(testPlayer)
	return w, w.Players()[0]
}

func TestDiagonalIsNotFaster(t *testing.T) {
	t.Parallel()
	w, p := newWalk()
	for range TickRate {
		w.Apply(testPlayer, Input{MoveX: 50, MoveY: 50})
		w.Step()
	}
	if d := math.Hypot(p.X-Width/2, p.Y-Height/2); math.Abs(d-PlayerSpeed) > 1e-6 {
		t.Fatalf("moved %v in one second, want %v", d, PlayerSpeed)
	}
}

func TestPlayerStaysInsideWorld(t *testing.T) {
	t.Parallel()
	w, p := newWalk()
	for range 60 * TickRate {
		w.Apply(testPlayer, Input{MoveX: -1})
		w.Step()
	}
	if x := p.X; x != PlayerRadius {
		t.Fatalf("x = %v, want %v", x, PlayerRadius)
	}
}

func TestNonFiniteInputIsIgnored(t *testing.T) {
	t.Parallel()
	w, p := newWalk()
	for _, in := range []Input{{MoveX: math.NaN()}, {MoveY: math.Inf(1)}, {Aim: math.NaN()}} {
		w.Apply(testPlayer, in)
		w.Step()
	}
	if p.X != Width/2 || p.Y != Height/2 || p.Aim != 0 {
		t.Fatalf("player changed: %+v", p)
	}
}
