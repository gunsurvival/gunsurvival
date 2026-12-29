package match

import (
	"slices"
	"strings"
	"testing"

	"google.golang.org/protobuf/proto"

	pb "github.com/gunsurvival/gunsurvival/server/gen/gunsurvival/v1"
	"github.com/gunsurvival/gunsurvival/server/internal/game"
)

func TestPlayersTalkButDoNotFlood(t *testing.T) {
	t.Parallel()
	h := &host{}
	m := newMatch(h, game.NewWorld(5), &Config{})
	if _, err := m.Join(1); err != nil {
		t.Fatal(err)
	}
	say := func(lines ...string) (heard []string) {
		h.messages = nil
		for _, line := range lines {
			data, err := proto.Marshal(&pb.ClientMessage{Payload: &pb.ClientMessage_Say{Say: &pb.Say{Text: line}}})
			if err != nil {
				t.Fatal(err)
			}
			m.Receive(1, data)
		}
		for _, message := range h.messages {
			if message.GetChat().GetPlayer() != 1 {
				t.Errorf("not from the player: %v", message)
			}
			heard = append(heard, message.GetChat().GetText())
		}
		return heard
	}
	expect := func(got []string, want ...string) {
		t.Helper()
		if !slices.Equal(got, want) {
			t.Errorf("heard %q, want %q", got, want)
		}
	}
	expect(say("I only watch"))
	m.world.Play(1, "Bean")
	expect(say(" chào\n\u202e bạn ", " \u200b ", strings.Repeat("ạ", 300)), "chào bạn", strings.Repeat("ạ", maxLine))
	expect(say("3", "4", "5", "6"), "3", "4", tooManyWord)
	for range muteTicks {
		expect(say("hello?"))
		m.Step()
	}
	expect(say("sorry"), "sorry")
}
