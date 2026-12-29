package netcode

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"sync/atomic"
	"time"
)

// MaxMessageBytes is the longest message a client may send.
const MaxMessageBytes = 16 << 10

// protocolVersion changes with the format of anything the library itself sends.
const protocolVersion = 3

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
	var heard atomic.Pointer[report]
	heard.Store(&report{at: time.Now()})
	go func() { cancel(write(running, conn, s, &heard)) }()
	err = r.read(running, conn, s, &heard)
	if cause := context.Cause(running); cause != nil {
		err = cause // writing failed first, and stopped the reading
	}
	log.InfoContext(ctx, "player left", "reason", err)
}

// report is what the client said last.
type report struct {
	ack uint32 // tick of the newest snapshot it has
	seq uint32 // its newest input
	at  time.Time
}

// add leaves out what is older: packets can overtake each other.
func (r report) add(p *inputPacket) *report {
	r.ack = max(r.ack, p.ack)
	if n := len(p.inputs); n > 0 && p.inputs[n-1].seq > r.seq {
		r.seq, r.at = p.inputs[n-1].seq, time.Now()
	}
	return &r
}

func (r *Room) read(ctx context.Context, conn Conn, s *seat, heard *atomic.Pointer[report]) error {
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
		heard.Store(heard.Load().add(&packet))
		r.queue(s, packet.inputs)
	}
}

func write(ctx context.Context, conn Conn, s *seat, heard *atomic.Pointer[report]) error {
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
			last := heard.Load()
			held := uint32(time.Since(last.at).Milliseconds()) //nolint:gosec // a connection does not last for weeks
			if err := conn.SendPacket(ctx, encoder.encode(snapshot, last.ack, echo{last.seq, held})); err != nil {
				return err
			}
		}
	}
}
