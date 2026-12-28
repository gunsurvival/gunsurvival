package protocol

import (
	"errors"
	"math"

	"github.com/gunsurvival/gunsurvival/server/internal/game"
)

const (
	// MaxClientPacketBytes is more than a full InputPacket needs.
	MaxClientPacketBytes = 256

	// Directions and angles are rounded by the client before it predicts with
	// them, so nothing is lost on the way.
	moveScale = 127
	aimBits   = 12
	aimScale  = 1 << aimBits / (2 * math.Pi)
)

// InputPacket is what a client sends every tick. It repeats the inputs before the
// newest, so a lost packet costs nothing.
type InputPacket struct {
	// Ack is the tick of the newest snapshot the client has, 0 for none.
	Ack uint32
	// Inputs are in order, oldest first.
	Inputs []game.Input
}

// DecodeInputs reads: ack, newest seq, how many inputs (4 bits), then the inputs from
// the newest back: a flag "same as the one after it", or x, y (8 bits) and aim.
func DecodeInputs(data []byte) (InputPacket, error) {
	r := bitReader{data: data}
	packet := InputPacket{Ack: r.number()}
	newest := r.number()
	count := r.bits(4)
	if r.err == nil && count > newest {
		return InputPacket{}, errors.New("more inputs than their numbers allow")
	}
	packet.Inputs = make([]game.Input, count)
	var in game.Input
	for i := range count {
		if i == 0 || !r.flag() {
			in.MoveX = float64(int8(r.bits(8))) / moveScale //nolint:gosec // the wire holds an int8
			in.MoveY = float64(int8(r.bits(8))) / moveScale //nolint:gosec // the wire holds an int8
			in.Aim = float64(r.bits(aimBits)) / aimScale
		}
		in.Seq = newest - i
		packet.Inputs[count-1-i] = in
	}
	return packet, r.err
}
