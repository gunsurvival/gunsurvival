// Package session is one player's visit, over any transport.
package session

import (
	"context"
	"log/slog"
	"sync/atomic"

	"github.com/gunsurvival/gunsurvival/server/internal/protocol"
	"github.com/gunsurvival/gunsurvival/server/internal/room"
)

// Conn is a connection to a client. ReadPacket is called from one goroutine and the
// Send methods from another.
type Conn interface {
	// ReadPacket waits for the next packet. Packets may be lost, repeated or reordered.
	ReadPacket(ctx context.Context) ([]byte, error)
	// SendMessage delivers data for certain and in order.
	SendMessage(ctx context.Context, data []byte) error
	// SendPacket may lose data. It is for data that the next packet replaces.
	SendPacket(ctx context.Context, data []byte) error
}

// Serve seats the client in r until the connection ends or the client breaks
// the protocol.
func Serve(ctx context.Context, conn Conn, r *room.Room, log *slog.Logger) {
	client := r.Join()
	defer client.Leave()
	log = log.With("id", client.ID)
	log.InfoContext(ctx, "player joined")

	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	var ack atomic.Uint32
	go func() { cancel(write(ctx, conn, client, &ack)) }()
	err := read(ctx, conn, client, &ack)
	if cause := context.Cause(ctx); cause != nil {
		err = cause // the write failed first, and stopped the read
	}
	log.InfoContext(ctx, "player left", "reason", err)
}

func read(ctx context.Context, conn Conn, client *room.Client, ack *atomic.Uint32) error {
	for {
		data, err := conn.ReadPacket(ctx)
		if err != nil {
			return err
		}
		packet, err := protocol.DecodeInputs(data)
		if err != nil {
			return err
		}
		// Packets can overtake each other.
		if packet.Ack > ack.Load() {
			ack.Store(packet.Ack)
		}
		client.QueueInputs(packet.Inputs)
	}
}

func write(ctx context.Context, conn Conn, client *room.Client, ack *atomic.Uint32) error {
	welcome, err := protocol.EncodeWelcome(client.ID)
	if err != nil {
		return err
	}
	if err := conn.SendMessage(ctx, welcome); err != nil {
		return err
	}
	encoder := protocol.NewSnapshotEncoder(client.ID)
	for {
		select {
		case <-ctx.Done():
			return nil
		case state := <-client.States():
			if err := conn.SendPacket(ctx, encoder.Encode(state, ack.Load())); err != nil {
				return err
			}
		}
	}
}
