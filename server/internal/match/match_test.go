package match

import (
	"testing"

	"google.golang.org/protobuf/proto"

	"github.com/gunsurvival/gunsurvival/netcode"
	pb "github.com/gunsurvival/gunsurvival/server/gen/gunsurvival/v1"
	"github.com/gunsurvival/gunsurvival/server/internal/game"
)

func TestInputsReachThePlayerWhoSentThem(t *testing.T) {
	t.Parallel()
	m := &match{world: game.NewWorld(5)}
	var welcome []byte
	for _, id := range []netcode.PlayerID{1, 2} {
		var err error
		if welcome, err = m.Join(id); err != nil {
			t.Fatal(err)
		}
	}
	var msg pb.ServerMessage
	if err := proto.Unmarshal(welcome, &msg); err != nil || msg.GetWelcome().GetMapSeed() != 5 {
		t.Fatalf("bad welcome: %v, %v", &msg, err)
	}

	// The values are listed in the order of the fields in realtime.
	values := map[string]float64{"moveX": 1, "moveY": -1, "aim": 2, "shoot": 1}
	fields := realtime(1).Input
	in := make([]float64, len(fields))
	for i, f := range fields {
		in[i] = values[f.Name]
	}
	first, second := *m.world.Players()[0], *m.world.Players()[1]
	m.Apply(2, in, 0)
	if now := m.world.Players()[0]; *now != first {
		t.Fatalf("the wrong player moved: %+v", now)
	}
	now := m.world.Players()[1]
	if now.X == second.X || now.Y == second.Y || now.Aim != 2 || now.Ammo != second.Ammo-1 || len(m.world.Bullets()) != 1 {
		t.Fatalf("got %+v", now)
	}

	m.Leave(1)
	if players := m.world.Players(); len(players) != 1 || players[0].ID != 2 {
		t.Fatalf("%d players left", len(players))
	}
}
