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
	m := &match{world: game.NewWorld()}
	var welcome []byte
	for _, id := range []netcode.PlayerID{1, 2} {
		var err error
		if welcome, err = m.Join(id); err != nil {
			t.Fatal(err)
		}
	}
	var msg pb.ServerMessage
	if err := proto.Unmarshal(welcome, &msg); err != nil || msg.GetWelcome().GetWorldWidth() != game.Width {
		t.Fatalf("bad welcome: %v, %v", &msg, err)
	}

	// The values are listed in the order of the fields in realtime.
	values := map[string]float64{"moveX": 1, "moveY": -1, "aim": 2}
	fields := realtime().Input
	in := make([]float64, len(fields))
	for i, f := range fields {
		in[i] = values[f.Name]
	}
	m.Apply(2, in)
	first, second := m.world.Players()[0], m.world.Players()[1]
	if first.X != game.Width/2 || second.X <= first.X || second.Y >= first.Y || second.Aim != 2 {
		t.Fatalf("got %+v and %+v", first, second)
	}

	m.Leave(1)
	if players := m.world.Players(); len(players) != 1 || players[0].ID != 2 {
		t.Fatalf("%d players left", len(players))
	}
}
