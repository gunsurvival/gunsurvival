package netcode

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"sync/atomic"
)

// MaxMessageBytes is the longest message a client may send.
const MaxMessageBytes = 16 << 10

// protocolVersion changes with the format of anything the library itself sends.
const protocolVersion = 2

// Conn is a connection to a client. The packages ws and wt make them. Read is called from
// one goroutine and the Send methods from another.
type Conn interface {
	Read(ctx context.Context) (Frame, error)
	// SendMessage delivers data for certain and in order.
	SendMessage(ctx context.Context, data []byte) error
	// SendPacket may lose data. It is for data that the next packet replaces.
	SendPacket(ctx context.Context, data []byte) error
}

// Frame is something a client sent.
type Frame struct {
	// Packet tells that the frame may have been lost, repeated or overtaken. Otherwise
	// it is a message.
	Packet bool
	Data   []byte
}

// hello is the first message on every connection. It tells the client how to read the rest.
type hello struct {
	Version       int      `json:"version"`
	Player        PlayerID `json:"player"`
	Ticket        string   `json:"ticket,omitempty"`
	TickRate      int      `json:"tick_rate,omitempty"`
	SnapshotEvery int      `json:"snapshot_every,omitempty"`
	Input         []Field  `json:"input,omitempty"`
	Entities      []Kind   `json:"entities,omitempty"`
}

func (r *Room) hello(s *seat) ([]byte, error) {
	h := hello{Version: protocolVersion, Player: s.player, Ticket: s.ticket}
	if rt := r.realtime; rt != nil {
		h.TickRate, h.SnapshotEvery, h.Input, h.Entities = rt.TickRate, rt.SnapshotEvery, rt.Input, rt.Entities
	}
	data, err := json.Marshal(h)
	if err != nil {
		return nil, fmt.Errorf("encode hello: %w", err)
	}
	return data, nil
}

// TicketParameter is where in the address of a connection the client puts its ticket.
const TicketParameter = "ticket"

// Serve seats the client in r until the connection ends or the client breaks the protocol.
//
// @param ticket brings the client back to the seat it had, if the game is a [Returner] and
// still waits. Otherwise it gets a new one.
func Serve(ctx context.Context, conn Conn, r *Room, ticket string, log *slog.Logger) {
	s, err := r.join(ticket)
	if err != nil {
		log.WarnContext(ctx, "player refused", "err", err)
		return
	}
	defer r.disconnect(s)
	log = log.With("player", s.player)
	log.InfoContext(ctx, "player joined")

	running, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	var ack atomic.Uint32
	go func() { cancel(write(running, conn, s, &ack)) }()
	err = r.read(running, conn, s, &ack)
	if cause := context.Cause(running); cause != nil {
		err = cause // writing failed first, and stopped the reading
	}
	log.InfoContext(ctx, "player left", "reason", err)
}

func (r *Room) read(ctx context.Context, conn Conn, s *seat, ack *atomic.Uint32) error {
	for {
		frame, err := conn.Read(ctx)
		if err != nil {
			return err
		}
		if !frame.Packet {
			r.receive(s, frame.Data)
			continue
		}
		if r.realtime == nil {
			return errors.New("a turn-based game takes no inputs")
		}
		packet, err := decodeInputs(r.realtime.Input, frame.Data)
		if err != nil {
			return err
		}
		if packet.ack > ack.Load() { // packets can overtake each other
			ack.Store(packet.ack)
		}
		r.queue(s, packet.inputs)
	}
}

func write(ctx context.Context, conn Conn, s *seat, ack *atomic.Uint32) error {
	encoder := snapshotEncoder{}
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-s.taken:
			return errors.New("they came back on another connection")
		case message, ok := <-s.messages:
			if !ok {
				return errors.New("client is too slow")
			}
			if err := conn.SendMessage(ctx, message); err != nil {
				return err
			}
		case snapshot := <-s.snapshots:
			if err := conn.SendPacket(ctx, encoder.encode(snapshot, ack.Load())); err != nil {
				return err
			}
		}
	}
}
