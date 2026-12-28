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

type match struct {
	host  netcode.Host
	world *game.World
}

// NewRoom makes a room with a new world.
func NewRoom(seed uint32) *netcode.Room {
	world := game.NewWorld(seed)
	return netcode.NewRealtimeRoom(realtime(world.Map.Size), func(host netcode.Host) netcode.Simulation {
		return &match{host: host, world: world}
	})
}

func (m *match) Join(p netcode.PlayerID) ([]byte, error) {
	data, err := proto.Marshal(&pb.ServerMessage{Payload: &pb.ServerMessage_Welcome{
		Welcome: &pb.Welcome{MapSeed: m.world.Seed},
	}})
	if err != nil {
		return nil, fmt.Errorf("encode welcome: %w", err)
	}
	m.world.Join(game.PlayerID(p))
	return data, nil
}

func (m *match) Leave(p netcode.PlayerID) { m.world.Leave(game.PlayerID(p)) }

// Receive ignores what it does not understand.
func (m *match) Receive(p netcode.PlayerID, data []byte) {
	var message pb.ClientMessage
	if err := proto.Unmarshal(data, &message); err != nil {
		return
	}
	if play := message.GetPlay(); play != nil {
		m.world.Play(game.PlayerID(p), cleanName(play.GetName(), uint32(p)))
	}
}

func (m *match) Apply(p netcode.PlayerID, in []float64, behind int) {
	m.world.Apply(game.PlayerID(p), inputOf(in), behind)
}

func (m *match) Step() {
	m.world.Step()
	news, rosterChanged := m.world.TakeNews()
	for _, n := range news {
		m.broadcast(&pb.ServerMessage{Payload: &pb.ServerMessage_Obituary{Obituary: &pb.Obituary{
			Victim: uint32(n.Victim), Killer: uint32(n.By.Player), Cause: causeOf(n.By.Cause),
			Gun: uint32(n.By.Gun), Dethroned: n.Dethroned, //nolint:gosec // a small index
		}}})
	}
	for _, warning := range m.world.TakeWarnings() {
		m.broadcast(&pb.ServerMessage{Payload: &pb.ServerMessage_Mischief{
			Mischief: &pb.Mischief{Kind: uint32(warning.Kind), Player: uint32(warning.Who)}, //nolint:gosec // a small index
		}})
	}
	if rosterChanged {
		m.broadcast(&pb.ServerMessage{Payload: &pb.ServerMessage_Roster{Roster: m.roster()}})
	}
}

func (m *match) Capture(p netcode.PlayerID, s *netcode.Snapshot) {
	capture(m.world.See(game.PlayerID(p)), s)
}

func (m *match) roster() *pb.Roster {
	roster := &pb.Roster{Leader: uint32(m.world.Leader())}
	for _, s := range m.world.Seats() {
		if s.Name == "" {
			continue // only watches
		}
		roster.Entries = append(roster.Entries, &pb.RosterEntry{
			Id: uint32(s.ID), Name: s.Name, Kills: uint32(s.Kills), Streak: uint32(s.Streak), //nolint:gosec // never negative
		})
	}
	return roster
}

func (m *match) broadcast(message *pb.ServerMessage) {
	data, err := proto.Marshal(message)
	if err != nil {
		panic(err) // names are valid UTF-8, so a message always encodes
	}
	m.host.Broadcast(data)
}

func causeOf(c game.Cause) pb.Cause {
	switch c {
	case game.ByBullet:
		return pb.Cause_CAUSE_BULLET
	case game.ByRicochet:
		return pb.Cause_CAUSE_RICOCHET
	case game.ByBlast:
		return pb.Cause_CAUSE_BLAST
	case game.ByDaemon:
		return pb.Cause_CAUSE_DAEMON
	case game.ByCrawler:
		return pb.Cause_CAUSE_CRAWLER
	case game.ByClown:
		return pb.Cause_CAUSE_CLOWN
	case game.ByCrab:
		return pb.Cause_CAUSE_CRAB
	case game.ByPython:
		return pb.Cause_CAUSE_PYTHON
	case game.ByElephant:
		return pb.Cause_CAUSE_ELEPHANT
	case game.BySky:
		return pb.Cause_CAUSE_SKY
	case game.ByPod:
		return pb.Cause_CAUSE_POD
	default:
		return pb.Cause_CAUSE_UNSPECIFIED
	}
}
