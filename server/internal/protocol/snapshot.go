package protocol

import (
	"math"

	"github.com/gunsurvival/gunsurvival/server/internal/game"
)

const (
	// Positions are sent in sixteenths of a unit.
	positionScale = 16
	positionBits  = 16

	// keptStates is how many sent snapshots a client may still name as its newest:
	// about two seconds. The client keeps as many.
	keptStates = 64
)

// State is one moment of the world, rounded to what the wire can hold. It never
// changes once made, so clients share it.
type State struct {
	Tick    uint32
	Players []PlayerState // ordered by ID
}

type PlayerState struct {
	ID       uint32
	InputSeq uint32
	X, Y     uint32
	Aim      uint32
}

// Capture copies what snapshots need out of the world.
func Capture(w *game.World) *State {
	s := &State{Tick: w.Tick(), Players: make([]PlayerState, 0, len(w.Players()))}
	for _, p := range w.Players() {
		s.Players = append(s.Players, PlayerState{
			ID: uint32(p.ID), InputSeq: p.InputSeq,
			X:   uint32(math.Round(p.X * positionScale)),
			Y:   uint32(math.Round(p.Y * positionScale)),
			Aim: uint32(int64(math.Round(p.Aim*aimScale))) & (1<<aimBits - 1), //nolint:gosec // wraps on purpose: an angle
		})
	}
	return s
}

// SnapshotEncoder writes snapshots for one client: only what differs from the
// newest snapshot that client is known to have. A lost snapshot is never sent
// again; the next one simply differs in more places.
type SnapshotEncoder struct {
	self game.PlayerID
	sent [keptStates]*State // by position in the order of sending
	next int
}

func NewSnapshotEncoder(self game.PlayerID) *SnapshotEncoder {
	return &SnapshotEncoder{self: self}
}

// Encode writes: tick, how many ticks older the base is (0 for none), the client's own
// newest input, then the changes to each player of the base, then the new players.
func (e *SnapshotEncoder) Encode(s *State, ack uint32) []byte {
	base := e.find(ack)
	e.sent[e.next%keptStates] = s
	e.next++

	var w bitWriter
	w.number(s.Tick)
	var old []PlayerState
	if base == nil {
		w.number(0)
	} else {
		w.number(s.Tick - base.Tick)
		old = base.Players
	}
	w.number(e.ownInputSeq(s))

	// Both lists are ordered by ID and new players always get higher ones.
	players := s.Players
	for _, before := range old {
		if len(players) == 0 || players[0].ID != before.ID {
			w.flag(true) // changed
			w.flag(true) // gone
			continue
		}
		writeChange(&w, before, players[0])
		players = players[1:]
	}
	w.number(uint32(len(players))) //nolint:gosec // a room never holds that many
	for _, p := range players {
		w.number(p.ID)
		w.bits(p.X, positionBits)
		w.bits(p.Y, positionBits)
		w.bits(p.Aim, aimBits)
	}
	return w.data
}

func (e *SnapshotEncoder) find(tick uint32) *State {
	for _, s := range &e.sent {
		if s != nil && s.Tick == tick {
			return s
		}
	}
	return nil
}

func (e *SnapshotEncoder) ownInputSeq(s *State) uint32 {
	for _, p := range s.Players {
		if p.ID == uint32(e.self) {
			return p.InputSeq
		}
	}
	return 0
}

// Sizes of a position change, by the two bits that announce them. 9 bits hold one
// snapshot of walking and 12 bits about ten.
const (
	stayed = iota
	movedLittle
	movedMore
	movedAnywhere
)

const (
	littleBits = 9
	moreBits   = 12
)

func writeChange(w *bitWriter, before, now PlayerState) {
	if before.X == now.X && before.Y == now.Y && before.Aim == now.Aim {
		w.flag(false)
		return
	}
	w.flag(true)
	w.flag(false) // not gone

	dx, dy := int(now.X)-int(before.X), int(now.Y)-int(before.Y)
	switch {
	case dx == 0 && dy == 0:
		w.bits(stayed, 2)
	case fits(dx, littleBits) && fits(dy, littleBits):
		w.bits(movedLittle, 2)
		w.bits(uint32(dx), littleBits) //nolint:gosec // two's complement, cut to its low bits
		w.bits(uint32(dy), littleBits) //nolint:gosec // two's complement, cut to its low bits
	case fits(dx, moreBits) && fits(dy, moreBits):
		w.bits(movedMore, 2)
		w.bits(uint32(dx), moreBits) //nolint:gosec // two's complement, cut to its low bits
		w.bits(uint32(dy), moreBits) //nolint:gosec // two's complement, cut to its low bits
	default:
		w.bits(movedAnywhere, 2)
		w.bits(now.X, positionBits)
		w.bits(now.Y, positionBits)
	}
	w.flag(before.Aim != now.Aim)
	if before.Aim != now.Aim {
		w.bits(now.Aim, aimBits)
	}
}

// fits tells whether v fits in n bits as two's complement.
func fits(v, n int) bool {
	limit := 1 << (n - 1)
	return v >= -limit && v < limit
}
