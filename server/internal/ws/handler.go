// Package ws connects WebSocket clients to a room.
package ws

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/coder/websocket"

	"github.com/gunsurvival/gunsurvival/server/internal/protocol"
	"github.com/gunsurvival/gunsurvival/server/internal/room"
)

const writeTimeout = 5 * time.Second

// Handler seats each connection in r. Cross-origin pages are refused.
func Handler(r *room.Room, log *slog.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		conn, err := websocket.Accept(w, req, nil)
		if err != nil {
			log.WarnContext(req.Context(), "websocket refused", "err", err) // Accept already replied
			return
		}
		defer func() { _ = conn.CloseNow() }()
		conn.SetReadLimit(protocol.MaxClientMessageBytes)

		client := r.Join()
		defer client.Leave()
		log.InfoContext(req.Context(), "player joined", "id", client.ID)

		ctx, cancel := context.WithCancel(req.Context())
		defer cancel()
		go func() {
			defer cancel()
			if werr := write(ctx, conn, client); werr != nil && ctx.Err() == nil {
				log.WarnContext(ctx, "write failed", "id", client.ID, "err", werr)
			}
		}()
		err = read(ctx, conn, client)
		log.InfoContext(req.Context(), "player left", "id", client.ID, "reason", err)
	})
}

// read returns when the connection ends or the client breaks the protocol.
func read(ctx context.Context, conn *websocket.Conn, client *room.Client) error {
	for {
		_, data, err := conn.Read(ctx)
		if err != nil {
			return fmt.Errorf("read: %w", err)
		}
		in, ok, err := protocol.DecodeInput(data)
		if err != nil {
			_ = conn.Close(websocket.StatusInvalidFramePayloadData, "malformed message")
			return err
		}
		if ok {
			client.ApplyInput(in)
		}
	}
}

func write(ctx context.Context, conn *websocket.Conn, client *room.Client) error {
	welcome, err := protocol.EncodeWelcome(client.ID)
	if err != nil {
		return err
	}
	if err := send(ctx, conn, welcome); err != nil {
		return err
	}
	for {
		select {
		case <-ctx.Done():
			return nil
		case data := <-client.Snapshots():
			if err := send(ctx, conn, data); err != nil {
				return err
			}
		}
	}
}

func send(ctx context.Context, conn *websocket.Conn, data []byte) error {
	ctx, cancel := context.WithTimeout(ctx, writeTimeout)
	defer cancel()
	if err := conn.Write(ctx, websocket.MessageBinary, data); err != nil {
		return fmt.Errorf("write: %w", err)
	}
	return nil
}
