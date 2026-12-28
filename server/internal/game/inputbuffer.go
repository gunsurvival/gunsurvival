package game

const (
	// maxQueuedInputs is a quarter of a second. Older inputs are dropped.
	maxQueuedInputs = TickRate / 4
	// catchUpAbove is a queue so long that the network must have stalled.
	catchUpAbove = 8
	// maxSavedMoves is how many moves a player may catch up on after a stall.
	maxSavedMoves = TickRate / 4
)

// inputBuffer turns inputs that arrive unevenly into one per tick, so that
// others see the player walk evenly.
//
// It finds its own length. When the network is late the queue runs empty and that
// tick plays nothing, which leaves one more input waiting from then on. When some
// input has been waiting all second long, one extra is played.
type inputBuffer struct {
	queue []Input
	last  uint32 // newest Seq ever queued

	// shortest is the shortest queue since the last extra input, over ticks ticks.
	shortest, ticks int

	// savedMoves goes up by one per tick and down by one per move. Without it,
	// sending more inputs would make a player faster.
	savedMoves int
}

// add ignores inputs it has seen: clients repeat them in case a packet is lost.
func (b *inputBuffer) add(in Input) {
	if in.Seq <= b.last || !in.valid() {
		return
	}
	b.last = in.Seq
	b.queue = append(b.queue, in)
}

// next calls play for each input of this tick. move is false for an input that
// the player may see acknowledged but gets no movement for.
func (b *inputBuffer) next(play func(in Input, move bool)) {
	b.savedMoves = min(b.savedMoves+1, maxSavedMoves)
	for len(b.queue) > maxQueuedInputs {
		play(b.take(), false)
	}
	b.playOne(play)

	b.shortest = min(b.shortest, len(b.queue))
	b.ticks++
	if len(b.queue) > catchUpAbove || (b.ticks >= TickRate && b.shortest > 0) {
		b.playOne(play)
		b.ticks = 0
	}
	if b.ticks == 0 || b.ticks >= TickRate {
		b.shortest, b.ticks = len(b.queue), 0
	}
}

func (b *inputBuffer) playOne(play func(in Input, move bool)) {
	if len(b.queue) == 0 {
		return
	}
	move := b.savedMoves > 0
	if move {
		b.savedMoves--
	}
	play(b.take(), move)
}

func (b *inputBuffer) take() Input {
	in := b.queue[0]
	b.queue = b.queue[1:]
	return in
}
