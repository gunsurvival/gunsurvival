// Package ws carries sessions over WebSocket, for clients that cannot use
// WebTransport. Everything arrives in order, so one lost packet delays all that
// follow.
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
	"github.com/gunsurvival/gunsurvival/server/internal/session"
)

const writeTimeout = 5 * time.Second

// The first byte of a frame to the client tells what follows.
const (
	messageFrame = 0
	packetFrame  = 1
)

// Handler seats each connection in r. Cross-origin pages are refused.
func Handler(r *room.Room, log *slog.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		c, err := websocket.Accept(w, req, nil)
		if err != nil {
			log.WarnContext(req.Context(), "websocket refused", "err", err) // Accept already replied
			return
		}
		c.SetReadLimit(protocol.MaxClientPacketBytes)
		session.Serve(req.Context(), conn{c}, r, log.With("transport", "websocket"))
		_ = c.Close(websocket.StatusNormalClosure, "")
	})
}

type conn struct{ ws *websocket.Conn }

func (c conn) ReadPacket(ctx context.Context) ([]byte, error) {
	_, data, err := c.ws.Read(ctx)
	if err != nil {
		return nil, fmt.Errorf("read: %w", err)
	}
	return data, nil
}

func (c conn) SendMessage(ctx context.Context, data []byte) error {
	return c.send(ctx, messageFrame, data)
}

func (c conn) SendPacket(ctx context.Context, data []byte) error {
	return c.send(ctx, packetFrame, data)
}

func (c conn) send(ctx context.Context, kind byte, data []byte) error {
	ctx, cancel := context.WithTimeout(ctx, writeTimeout)
	defer cancel()
	if err := c.ws.Write(ctx, websocket.MessageBinary, append([]byte{kind}, data...)); err != nil {
		return fmt.Errorf("write: %w", err)
	}
	return nil
}
