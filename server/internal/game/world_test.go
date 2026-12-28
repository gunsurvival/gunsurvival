package game

import (
	"math"
	"testing"
)

const perTick = float64(PlayerSpeed) / TickRate

// walker is a player who sends one input per tick, to the right.
type walker struct {
	w   *World
	id  PlayerID
	seq uint32
}

func newWalker() *walker {
	w := NewWorld()
	return &walker{w: w, id: w.AddPlayer()}
}

func (p *walker) send(in Input) {
	p.seq++
	in.Seq = p.seq
	p.w.QueueInput(p.id, in)
}

func (p *walker) player() *Player { return p.w.Players()[0] }

func TestDiagonalIsNotFaster(t *testing.T) {
	t.Parallel()
	p := newWalker()
	for range TickRate {
		p.send(Input{MoveX: 50, MoveY: 50})
		p.w.Step()
	}
	if d := math.Hypot(p.player().X-Width/2, p.player().Y-Height/2); math.Abs(d-PlayerSpeed) > 1e-6 {
		t.Fatalf("moved %v in one second, want %v", d, PlayerSpeed)
	}
}

func TestPlayerStaysInsideWorld(t *testing.T) {
	t.Parallel()
	p := newWalker()
	for range 60 * TickRate {
		p.send(Input{MoveX: -1})
		p.w.Step()
	}
	if x := p.player().X; x != PlayerRadius {
		t.Fatalf("x = %v, want %v", x, PlayerRadius)
	}
}

func TestFloodingInputsIsNotFaster(t *testing.T) {
	t.Parallel()
	p := newWalker()
	for range TickRate {
		for range 10 {
			p.send(Input{MoveX: 1})
		}
		p.w.Step()
	}
	if d := p.player().X - Width/2; d > PlayerSpeed+1e-6 {
		t.Fatalf("moved %v in one second, want at most %v", d, PlayerSpeed)
	}
}

func TestInputsAreEvenedOut(t *testing.T) {
	t.Parallel()
	p := newWalker()
	uneven := 0
	for tick := range 10 * TickRate {
		// Three inputs arrive together every third tick.
		if tick%3 == 0 {
			for range 3 {
				p.send(Input{MoveX: 1})
			}
		}
		before := p.player().X
		p.w.Step()
		if tick > TickRate && math.Abs(p.player().X-before-perTick) > 1e-6 && p.player().X < Width-PlayerRadius {
			uneven++
		}
	}
	if uneven > 0 {
		t.Fatalf("%d uneven ticks", uneven)
	}
}

func TestStallIsCaughtUp(t *testing.T) {
	t.Parallel()
	p := newWalker()
	for range 12 {
		p.w.Step() // the network is stuck
	}
	for range 12 {
		p.send(Input{MoveX: 1})
	}
	sent := 12
	for range 10 * TickRate {
		p.w.Step()
		p.send(Input{})
		sent++
	}
	if d := p.player().X - Width/2; math.Abs(d-12*perTick) > 1e-6 {
		t.Fatalf("moved %v, want all 12 steps", d)
	}
	if waiting := sent - int(p.player().InputSeq); waiting > 2 {
		t.Fatalf("%d inputs still waiting", waiting)
	}
}

func TestRepeatedInputsCountOnce(t *testing.T) {
	t.Parallel()
	w := NewWorld()
	id := w.AddPlayer()
	for range 5 {
		w.QueueInput(id, Input{Seq: 1, MoveX: 1})
		w.Step()
	}
	if d := w.Players()[0].X - Width/2; math.Abs(d-perTick) > 1e-6 {
		t.Fatalf("moved %v, want %v", d, perTick)
	}
}

func TestNonFiniteInputIsIgnored(t *testing.T) {
	t.Parallel()
	p := newWalker()
	for _, in := range []Input{{MoveX: math.NaN()}, {MoveY: math.Inf(1)}, {Aim: math.NaN()}} {
		p.send(in)
		p.w.Step()
	}
	if got := p.player(); got.X != Width/2 || got.Y != Height/2 || got.Aim != 0 {
		t.Fatalf("player changed: %+v", got)
	}
}
