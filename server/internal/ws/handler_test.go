package ws

import (
	"context"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/coder/websocket"
	"google.golang.org/protobuf/proto"

	pb "github.com/gunsurvival/gunsurvival/server/gen/gunsurvival/v1"
	"github.com/gunsurvival/gunsurvival/server/internal/game"
	"github.com/gunsurvival/gunsurvival/server/internal/room"
)

func receive(t *testing.T, ctx context.Context, c *websocket.Conn) *pb.ServerMessage {
	t.Helper()
	_, data, err := c.Read(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var msg pb.ServerMessage
	if err := proto.Unmarshal(data, &msg); err != nil {
		t.Fatal(err)
	}
	return &msg
}

func TestTwoPlayersSeeEachOtherMoveAndLeave(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	r := room.New()
	go r.Run(ctx)
	srv := httptest.NewServer(Handler(r))
	defer srv.Close()

	dial := func() (*websocket.Conn, uint32) {
		c, _, err := websocket.Dial(ctx, srv.URL, nil)
		if err != nil {
			t.Fatal(err)
		}
		w := receive(t, ctx, c).GetWelcome()
		if w == nil {
			t.Fatal("first message is not Welcome")
		}
		return c, w.PlayerId
	}
	a, _ := dial()
	defer a.CloseNow()
	b, bID := dial()
	defer b.CloseNow()

	input, err := proto.Marshal(&pb.ClientMessage{Payload: &pb.ClientMessage_Input{
		Input: &pb.Input{MoveX: 1},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if err := b.Write(ctx, websocket.MessageBinary, input); err != nil {
		t.Fatal(err)
	}

	// seen reports whether a's next snapshot has b in it, and where.
	seen := func() (x float32, ok bool) {
		for _, p := range receive(t, ctx, a).GetSnapshot().GetPlayers() {
			if p.Id == bID {
				return p.X, true
			}
		}
		return 0, false
	}
	for { // the context deadline fails the test if this never happens
		if x, ok := seen(); ok && x > game.Width/2 {
			break
		}
	}
	b.CloseNow()
	for {
		if _, ok := seen(); !ok {
			break
		}
	}
}
