// Package match plays the game in a netcode room: it translates between the game's own
// types and what travels. Nothing else on the server knows the wire format.
package match

import (
	"fmt"

	"google.golang.org/protobuf/proto"

	"github.com/gunsurvival/gunsurvival/netcode"
	pb "github.com/gunsurvival/gunsurvival/server/gen/gunsurvival/v1"
	"github.com/gunsurvival/gunsurvival/server/internal/game"
	"github.com/gunsurvival/gunsurvival/server/internal/rules"
)

const (
	snapshotEvery = 2 // ticks: 30 snapshots per second

	moveStep     = 1.0 / 127
	positionStep = 1.0 / 16

	// A bullet's birth travels as its tick modulo this, more than any bullet lives.
	bornWraps = 256

	// maxID is far more than ever join one room, or are fired in it before it restarts. IDs
	// of bullets start again after it.
	maxID = 1<<24 - 1
)

// The kinds of entities, by their place in realtime.Entities.
const (
	playerKind = iota
	bulletKind
)

// realtime names what travels. The client's types in client/src/game use the same names.
// Apply and Capture list the values in the same order.
func realtime(size float64) netcode.Realtime {
	return netcode.Realtime{
		TickRate:      rules.TickRate,
		SnapshotEvery: snapshotEvery,
		Input: []netcode.Field{
			netcode.Range("moveX", -1, 1, moveStep),
			netcode.Range("moveY", -1, 1, moveStep),
			netcode.Angle("aim"),
			netcode.Flag("shoot"),
			netcode.Flag("reload"),
		},
		Entities: []netcode.Kind{
			playerKind: {Name: "player", Fields: []netcode.Field{
				netcode.Range("x", 0, size, positionStep),
				netcode.Range("y", 0, size, positionStep),
				netcode.Angle("aim"),
				netcode.Count("health", rules.MaxHealth),
				netcode.Count("ammo", 255),
				netcode.Count("wait", 255),
				netcode.Flag("reloading"),
				netcode.Flag("protected"),
			}},
			bulletKind: {Name: "bullet", Fields: []netcode.Field{
				fixed(netcode.Range("x", 0, size, positionStep)),
				fixed(netcode.Range("y", 0, size, positionStep)),
				fixed(netcode.Angle("angle")),
				netcode.Count("owner", maxID),
				netcode.Count("born", bornWraps-1),
				netcode.Count("ended", rules.MaxLife),
			}},
		},
	}
}

// fixed marks a field that never changes, so there is nothing to blend.
func fixed(f netcode.Field) netcode.Field {
	f.Discrete = true
	return f
}

type match struct{ world *game.World }

// NewRoom makes a room with a new world.
func NewRoom(seed uint32) *netcode.Room {
	world := game.NewWorld(seed)
	return netcode.NewRealtimeRoom(realtime(world.Map.Size), func(netcode.Host) netcode.Simulation {
		return &match{world: world}
	})
}

func (m *match) Join(p netcode.PlayerID) ([]byte, error) {
	m.world.AddPlayer(game.PlayerID(p))
	data, err := proto.Marshal(&pb.ServerMessage{Payload: &pb.ServerMessage_Welcome{
		Welcome: &pb.Welcome{MapSeed: m.world.Seed},
	}})
	if err != nil {
		return nil, fmt.Errorf("encode welcome: %w", err)
	}
	return data, nil
}

func (m *match) Leave(p netcode.PlayerID) { m.world.RemovePlayer(game.PlayerID(p)) }

// Receive ignores everything: the client has no messages to send yet.
func (*match) Receive(netcode.PlayerID, []byte) {}

func (m *match) Apply(p netcode.PlayerID, in []float64, behind int) {
	m.world.Apply(game.PlayerID(p), rules.Input{
		MoveX: in[0], MoveY: in[1], Aim: in[2], Shoot: in[3] != 0, Reload: in[4] != 0,
	}, behind)
}

func (m *match) Step() { m.world.Step() }

func (m *match) Capture(s *netcode.Snapshot) {
	for _, p := range m.world.Players() {
		s.Add(playerKind, uint32(p.ID), p.X, p.Y, p.Aim,
			float64(p.Health), float64(p.Ammo), float64(p.Wait), number(p.Reloading), number(p.Protected))
	}
	for _, b := range m.world.Bullets() {
		s.Add(bulletKind, uint32(b.ID)&maxID, b.X, b.Y, b.Angle,
			float64(b.Owner), float64(b.Born%bornWraps), float64(b.Ended))
	}
}

func number(b bool) float64 {
	if b {
		return 1
	}
	return 0
}
