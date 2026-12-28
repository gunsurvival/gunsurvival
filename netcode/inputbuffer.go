package netcode

// inputBuffer turns inputs that arrive unevenly into one per tick, so that others
// see the player move evenly.
//
// It finds its own length. When the network is late the queue runs empty and that tick
// plays nothing, which leaves one more input waiting from then on. When some input has
// been waiting for a whole second, one extra is played.
type inputBuffer struct {
	second int // in ticks

	queue []input
	added uint32 // newest seq ever queued
	seq   uint32 // newest seq taken out

	// shortest is the shortest queue in the last ticks ticks.
	shortest, ticks int

	// saved goes up by one per tick and down by one per input played. Without it, a
	// client that sends more inputs would play faster than the others.
	saved int
}

// add ignores inputs it has seen: clients repeat them in case a packet is lost.
func (b *inputBuffer) add(in input) {
	if in.seq <= b.added {
		return
	}
	b.added = in.seq
	b.queue = append(b.queue, in)
}

// next calls play for each input of this tick, usually one.
func (b *inputBuffer) next(play func(values []float64)) {
	// A quarter of a second is the most that waits and the most a player may catch up on.
	most := b.second / 4
	b.saved = min(b.saved+1, most)
	for len(b.queue) > most {
		b.take()
	}
	b.playOne(play)

	b.shortest = min(b.shortest, len(b.queue))
	b.ticks++
	stalled := len(b.queue) > most/2
	if stalled || b.ticks >= b.second {
		if stalled || b.shortest > 0 {
			b.playOne(play)
		}
		b.shortest, b.ticks = len(b.queue), 0
	}
}

// playOne plays the next input, or skips it when the player has had all their moves. The
// client then corrects its prediction.
func (b *inputBuffer) playOne(play func(values []float64)) {
	if len(b.queue) == 0 {
		return
	}
	in := b.take()
	if b.saved > 0 {
		b.saved--
		play(in.values)
	}
}

func (b *inputBuffer) take() input {
	in := b.queue[0]
	b.queue = b.queue[1:]
	b.seq = in.seq
	return in
}
