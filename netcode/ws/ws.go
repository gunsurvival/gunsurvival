// Package ws connects players over WebSocket: all that a turn-based game needs, and the
// fallback for clients that cannot use WebTransport. Everything arrives in order, so
// one lost packet delays all that follow.
package ws

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/coder/websocket"

	"github.com/gunsurvival/gunsurvival/netcode"
)

const writeTimeout = 5 * time.Second

// The first byte of every frame tells what follows.
const (
	messageFrame = 0
	packetFrame  = 1
)

// Handler seats each connection in r. Pages from other origins are refused.
func Handler(r *netcode.Room, log *slog.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		c, err := websocket.Accept(w, req, nil)
		if err != nil {
			log.WarnContext(req.Context(), "websocket refused", "err", err) // Accept already replied
			return
		}
		c.SetReadLimit(netcode.MaxMessageBytes + 1)
		netcode.Serve(req.Context(), conn{c}, r, req.URL.Query().Get(netcode.TicketParameter), log.With("transport", "websocket"))
		_ = c.Close(websocket.StatusNormalClosure, "")
	})
}

type conn struct{ ws *websocket.Conn }

func (c conn) Read(ctx context.Context) (netcode.Frame, error) {
	_, data, err := c.ws.Read(ctx)
	if err != nil {
		return netcode.Frame{}, fmt.Errorf("read: %w", err)
	}
	if len(data) == 0 || data[0] > packetFrame {
		return netcode.Frame{}, errors.New("unknown kind of frame")
	}
	return netcode.Frame{Packet: data[0] == packetFrame, Data: data[1:]}, nil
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
