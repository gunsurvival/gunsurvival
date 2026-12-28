// Package match plays the game in a netcode room: it translates between the game's own
// types and what travels. Nothing else on the server knows the wire format.
package match

import (
	"fmt"

	"google.golang.org/protobuf/proto"

	"github.com/gunsurvival/gunsurvival/netcode"
	pb "github.com/gunsurvival/gunsurvival/server/gen/gunsurvival/v1"
	"github.com/gunsurvival/gunsurvival/server/internal/game"
)

const (
	snapshotEvery = 2 // ticks: 30 snapshots per second

	moveStep     = 1.0 / 127
	positionStep = 1.0 / 16
)

// The kinds of entities, by their place in realtime.Entities.
const playerKind = 0

// realtime names what travels. The client's types in client/src/game use the same names.
// Apply and Capture list the values in the same order.
func realtime() netcode.Realtime {
	return netcode.Realtime{
		TickRate:      game.TickRate,
		SnapshotEvery: snapshotEvery,
		Input: []netcode.Field{
			netcode.Range("moveX", -1, 1, moveStep),
			netcode.Range("moveY", -1, 1, moveStep),
			netcode.Angle("aim"),
		},
		Entities: []netcode.Kind{
			playerKind: {Name: "player", Fields: []netcode.Field{
				netcode.Range("x", 0, game.Width, positionStep),
				netcode.Range("y", 0, game.Height, positionStep),
				netcode.Angle("aim"),
			}},
		},
	}
}

type match struct{ world *game.World }

// NewRoom makes a room with an empty world.
func NewRoom() *netcode.Room {
	return netcode.NewRealtimeRoom(realtime(), func(netcode.Host) netcode.Simulation {
		return &match{world: game.NewWorld()}
	})
}

func (m *match) Join(p netcode.PlayerID) ([]byte, error) {
	m.world.AddPlayer(game.PlayerID(p))
	data, err := proto.Marshal(&pb.ServerMessage{Payload: &pb.ServerMessage_Welcome{
		Welcome: &pb.Welcome{
			WorldWidth: game.Width, WorldHeight: game.Height,
			PlayerSpeed: game.PlayerSpeed, PlayerRadius: game.PlayerRadius,
		},
	}})
	if err != nil {
		return nil, fmt.Errorf("encode welcome: %w", err)
	}
	return data, nil
}

func (m *match) Leave(p netcode.PlayerID) { m.world.RemovePlayer(game.PlayerID(p)) }

// Receive ignores everything: the client has no messages to send yet.
func (*match) Receive(netcode.PlayerID, []byte) {}

func (m *match) Apply(p netcode.PlayerID, in []float64) {
	m.world.Apply(game.PlayerID(p), game.Input{MoveX: in[0], MoveY: in[1], Aim: in[2]})
}

func (m *match) Step() { m.world.Step() }

func (m *match) Capture(s *netcode.Snapshot) {
	for _, p := range m.world.Players() {
		s.Add(playerKind, uint32(p.ID), p.X, p.Y, p.Aim)
	}
}
