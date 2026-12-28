package ws

import (
	"context"
	"log/slog"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/coder/websocket"
	"google.golang.org/protobuf/proto"

	pb "github.com/gunsurvival/gunsurvival/server/gen/gunsurvival/v1"
	"github.com/gunsurvival/gunsurvival/server/internal/protocol"
	"github.com/gunsurvival/gunsurvival/server/internal/room"
)

// The client's tests and make bench-net cover what is inside the packets.
func TestPlayerJoinsMovesAndLeaves(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	r := room.New()
	go r.Run(ctx)
	srv := httptest.NewServer(Handler(r, slog.New(slog.DiscardHandler)))
	defer srv.Close()

	watcher := r.Join()
	// waitFor returns once the watcher sees a state like that; the deadline fails the test.
	waitFor := func(what string, ok func(*protocol.State) bool) {
		t.Helper()
		for {
			select {
			case s := <-watcher.States():
				if ok(s) {
					return
				}
			case <-ctx.Done():
				t.Fatalf("never saw: %s", what)
			}
		}
	}

	c, _, err := websocket.Dial(ctx, srv.URL, nil) //nolint:bodyclose // Dial's doc: the body never needs closing
	if err != nil {
		t.Fatal(err)
	}
	defer c.CloseNow()
	_, frame, err := c.Read(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var msg pb.ServerMessage
	if err = proto.Unmarshal(frame[1:], &msg); err != nil || frame[0] != messageFrame || msg.GetWelcome() == nil {
		t.Fatalf("first frame is not Welcome: %v, %v", frame, err)
	}
	if _, frame, err = c.Read(ctx); err != nil || frame[0] != packetFrame {
		t.Fatalf("second frame is not a snapshot: %v, %v", frame, err)
	}

	waitFor("two players", func(s *protocol.State) bool { return len(s.Players) == 2 })
	start := (<-watcher.States()).Players[1].X
	// ack 0, seq 1, one input: full speed to the right.
	if err = c.Write(ctx, websocket.MessageBinary, []byte{0x20, 0xc4, 0x1f, 0, 0, 0}); err != nil {
		t.Fatal(err)
	}
	waitFor("a step", func(s *protocol.State) bool { return len(s.Players) == 2 && s.Players[1].X > start })
	c.CloseNow()
	waitFor("one player", func(s *protocol.State) bool { return len(s.Players) == 1 })
}
