package ws

import (
	"context"
	"log/slog"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/gunsurvival/gunsurvival/netcode/internal/nettest"
)

func TestSession(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	g := nettest.NewGame()
	srv := httptest.NewServer(Handler(g.Room, slog.New(slog.DiscardHandler)))
	defer srv.Close()

	c, _, err := websocket.Dial(ctx, srv.URL, nil) //nolint:bodyclose // Dial's doc: the body never needs closing
	if err != nil {
		t.Fatal(err)
	}
	c.SetReadLimit(1 << 20)
	g.Play(ctx, t, conn{c}, func() { c.CloseNow() })
}
