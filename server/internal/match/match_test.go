package match

import (
	"slices"
	"testing"

	"google.golang.org/protobuf/proto"

	"github.com/gunsurvival/gunsurvival/netcode"
	pb "github.com/gunsurvival/gunsurvival/server/gen/gunsurvival/v1"
	"github.com/gunsurvival/gunsurvival/server/internal/game"
)

// host keeps what is broadcast.
type host struct{ messages []*pb.ServerMessage }

func (*host) Send(netcode.PlayerID, []byte) {}
func (*host) Do(func())                     {}
func (h *host) Broadcast(data []byte) {
	message := &pb.ServerMessage{}
	if err := proto.Unmarshal(data, message); err != nil {
		panic(err)
	}
	h.messages = append(h.messages, message)
}

func TestTheMatchCanBeFull(t *testing.T) {
	t.Parallel()
	m := newMatch(&host{}, game.NewWorld(5), &Config{Players: 2, Bots: 5})
	for id := range netcode.PlayerID(3) {
		if _, err := m.Join(id + 1); (err != nil) != (id == 2) {
			t.Errorf("player %d: %v", id+1, err)
		}
		m.staff()
	}
	m.Away(1)
	if _, err := m.Return(1); err != nil || !m.isFull() {
		t.Errorf("no way back: %v", err)
	}
	m.Leave(1)
	if _, err := m.Join(4); err != nil {
		t.Error(err)
	}
}

func TestPlayersComeInByNameAndMoveOnTheirOwn(t *testing.T) {
	t.Parallel()
	h := &host{}
	m := newMatch(h, game.NewWorld(5), &Config{})
	for _, id := range []netcode.PlayerID{1, 2} {
		welcome, err := m.Join(id)
		if err != nil {
			t.Fatal(err)
		}
		var message pb.ServerMessage
		if err = proto.Unmarshal(welcome, &message); err != nil || message.GetWelcome().GetMapSeed() != 5 {
			t.Fatalf("bad welcome: %v, %v", &message, err)
		}
	}
	if m.world.See(1).Self != nil {
		t.Fatal("plays without asking to")
	}
	for id, name := range []string{"Bean", "\n"} {
		data, err := proto.Marshal(&pb.ClientMessage{Payload: &pb.ClientMessage_Play{Play: &pb.Play{Name: name}}})
		if err != nil {
			t.Fatal(err)
		}
		m.Receive(netcode.PlayerID(id+1), data)
	}
	m.Receive(1, []byte("nonsense"))
	m.Step()
	entries := h.messages[len(h.messages)-1].GetRoster().GetEntries()
	if len(entries) != 2 || entries[0].GetName() != "Bean" || entries[1].GetName() == "" {
		t.Fatalf("roster %v", entries)
	}

	// The values are listed in the order of the fields in realtime.
	values := map[string]float64{"moveX": 1, "moveY": -1, "aim": 2, "shoot": 1}
	fields := realtime(1).Input
	in := make([]float64, len(fields))
	for i, f := range fields {
		in[i] = values[f.Name]
	}
	first, second := *m.world.See(1).Self, *m.world.See(2).Self
	m.Apply(2, in, 0)
	if now := m.world.See(1).Self; now.Place != first.Place {
		t.Fatalf("the wrong player moved: %+v", now)
	}
	now := m.world.See(2)
	if now.Self.Place == second.Place || now.Self.Aim != 2 || now.Self.Slots[0].Loaded != second.Slots[0].Loaded-1 || len(now.Bullets) != 1 {
		t.Fatalf("got %+v", now)
	}
}

func TestNamesAreFitForDisplay(t *testing.T) {
	t.Parallel()
	for name, want := range map[string]string{
		"  Khoa   Đậu ":                 "Khoa Đậu",
		"a\u202eb\u0000c\n\td":          "abc d",
		"an extremely long name indeed": "an extremely lon",
		"\xff\xfe!":                     "!",
	} {
		if got := cleanName(name, 1); got != want {
			t.Errorf("%q became %q, want %q", name, got, want)
		}
	}
	if got := cleanName(" \u200b ", 3); !slices.Contains(nicknames, got) {
		t.Errorf("an empty name became %q", got)
	}
	for _, name := range nicknames {
		if len(name) > maxNameLength {
			t.Errorf("%q is too long", name)
		}
	}
}
