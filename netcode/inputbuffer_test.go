package netcode

import "testing"

const second = 60

// player sends inputs numbered from 1 and counts what the buffer plays.
type player struct {
	buffer inputBuffer
	sent   uint32
	played int
}

func newPlayer() *player { return &player{buffer: inputBuffer{second: second}} }

func (p *player) send(n int) {
	for range n {
		p.sent++
		p.buffer.add(input{seq: p.sent})
	}
}

// tick returns how many inputs it played.
func (p *player) tick() int {
	before := p.played
	p.buffer.next(func([]float64) { p.played++ })
	return p.played - before
}

func TestFloodingIsNotFaster(t *testing.T) {
	t.Parallel()
	p := newPlayer()
	for range second {
		p.send(10)
		p.tick()
	}
	if p.played > second {
		t.Fatalf("%d inputs in %d ticks", p.played, second)
	}
}

func TestUnevenInputsAreEvenedOut(t *testing.T) {
	t.Parallel()
	p := newPlayer()
	for tick := range 10 * second {
		if tick%3 == 0 {
			p.send(3)
		}
		if n := p.tick(); n != 1 && tick > 2*second {
			t.Fatalf("tick %d played %d inputs", tick, n)
		}
	}
}

func TestStallIsCaughtUp(t *testing.T) {
	t.Parallel()
	p := newPlayer()
	for range 12 {
		p.tick() // the network is stuck
	}
	p.send(12)
	for range 10 * second {
		p.tick()
		p.send(1)
	}
	if waiting := int(p.sent) - p.played; waiting > 2 {
		t.Fatalf("%d inputs lost or still waiting", waiting)
	}
}

func TestRepeatedAndOvertakenInputsPlayOnce(t *testing.T) {
	t.Parallel()
	p := newPlayer()
	for _, seq := range []uint32{1, 2, 1, 2, 3, 2} {
		p.buffer.add(input{seq: seq})
	}
	for range 10 {
		p.tick()
	}
	if p.played != 3 || p.buffer.seq != 3 {
		t.Fatalf("played %d, up to %d", p.played, p.buffer.seq)
	}
}
