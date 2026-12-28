// Package nettest holds the test that every transport must pass.
package nettest

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/gunsurvival/gunsurvival/netcode"
)

// Enough entities that a snapshot does not fit in a datagram.
const entities = 1000

// Game echoes messages and reports what else happened.
type Game struct {
	Room    *netcode.Room
	host    netcode.Host
	applied chan float64
	left    chan struct{}
}

// NewGame makes a game for one player. Its room is not running yet.
func NewGame() *Game {
	g := &Game{applied: make(chan float64, 1), left: make(chan struct{})}
	g.Room = netcode.NewRealtimeRoom(netcode.Realtime{
		TickRate: 60, SnapshotEvery: 2,
		Input:    []netcode.Field{netcode.Flag("go")},
		Entities: []netcode.Kind{{Name: "thing", Fields: []netcode.Field{netcode.Count("value", 200)}}},
	}, func(h netcode.Host) netcode.Simulation {
		g.host = h
		return g
	})
	return g
}

func (*Game) Join(netcode.PlayerID) ([]byte, error)              { return []byte("welcome"), nil }
func (g *Game) Leave(netcode.PlayerID)                           { close(g.left) }
func (g *Game) Receive(p netcode.PlayerID, message []byte)       { g.host.Send(p, message) }
func (g *Game) Apply(_ netcode.PlayerID, input []float64, _ int) { g.applied <- input[0] }
func (*Game) Step()                                              {}

func (*Game) Capture(_ netcode.PlayerID, s *netcode.Snapshot) {
	for id := range uint32(entities) {
		s.Add(0, id+1, float64(id%100))
	}
}

// Play is a whole session. hangUp ends the client's connection.
func (g *Game) Play(ctx context.Context, t *testing.T, client netcode.Conn, hangUp func()) {
	t.Helper()
	go g.Room.Run(ctx)
	next := func(packet bool) []byte {
		t.Helper()
		for {
			f, err := client.Read(ctx)
			if err != nil {
				t.Fatal(err)
			}
			if f.Packet == packet {
				return f.Data
			}
		}
	}

	var hello struct {
		Player   netcode.PlayerID `json:"player"`
		Entities []netcode.Kind   `json:"entities"`
	}
	if err := json.Unmarshal(next(false), &hello); err != nil || hello.Player != 1 || len(hello.Entities) != 1 {
		t.Fatalf("bad hello: %+v, %v", hello, err)
	}
	if got := string(next(false)); got != "welcome" {
		t.Fatalf("got %q instead of the welcome", got)
	}
	if got := next(true); len(got) < entities {
		t.Fatalf("a snapshot of only %d bytes", len(got))
	}

	long := make([]byte, netcode.MaxMessageBytes)
	if err := client.SendMessage(ctx, long); err != nil {
		t.Fatal(err)
	}
	if got := next(false); len(got) != len(long) {
		t.Fatalf("a message of %d bytes came back as %d", len(long), len(got))
	}

	// No snapshot seen, none on screen, newest input 1, one input, its flag set.
	if err := client.SendPacket(ctx, []byte{0x00, 0x84, 0x08}); err != nil {
		t.Fatal(err)
	}
	select {
	case v := <-g.applied:
		if v != 1 {
			t.Fatalf("applied %v", v)
		}
	case <-ctx.Done():
		t.Fatal("the input was never applied")
	}

	hangUp()
	select {
	case <-g.left:
	case <-ctx.Done():
		t.Fatal("the player never left")
	}
}
