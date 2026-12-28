package netcode

import "errors"

// maxInputPacket is more than a full packet of inputs needs.
const maxInputPacket = 512

// input is what a player did during one tick.
type input struct {
	seq uint32
	// saw is the tick of the world on the player's screen at that moment, 0 if none.
	saw    uint32
	values []float64
}

// inputPacket is what a client sends every tick. It repeats the inputs before the
// newest, so a lost packet costs nothing.
type inputPacket struct {
	// ack is the tick of the newest snapshot the client has, 0 for none.
	ack uint32
	// inputs are in order, oldest first.
	inputs []input
}

// decodeInputs reads: ack, how many ticks older the world on screen was, newest seq, how many inputs (4 bits), then the inputs from the
// newest back, each but the first after a flag "same as the one after it".
func decodeInputs(fields []Field, data []byte) (inputPacket, error) {
	if len(data) > maxInputPacket {
		return inputPacket{}, errors.New("input packet is too long")
	}
	r := bitReader{data: data}
	packet := inputPacket{ack: r.number()}
	saw := packet.ack - min(r.number(), packet.ack)
	newest := r.number()
	count := r.bits(4)
	if r.err == nil && count > newest {
		return inputPacket{}, errors.New("more inputs than their numbers allow")
	}
	packet.inputs = make([]input, count)
	var values []float64
	for i := range count {
		if i == 0 || !r.flag() {
			values = make([]float64, len(fields))
			for f := range fields {
				values[f] = fields[f].fromRaw(min(r.bits(fields[f].bits()), fields[f].Steps))
			}
		}
		packet.inputs[count-1-i] = input{seq: newest - i, saw: saw - min(i, saw), values: values}
	}
	return packet, r.err
}
