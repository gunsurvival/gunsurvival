package match

import (
	"context"
	"sync"
	"testing"

	"google.golang.org/protobuf/proto"

	pb "github.com/gunsurvival/gunsurvival/server/gen/gunsurvival/v1"
	"github.com/gunsurvival/gunsurvival/server/internal/banter"
	"github.com/gunsurvival/gunsurvival/server/internal/bots"
	"github.com/gunsurvival/gunsurvival/server/internal/game"
	"github.com/gunsurvival/gunsurvival/server/internal/rules"
)

// room lets answers in between two ticks, as a real one does.
type room struct {
	host

	mu sync.Mutex
}

func (r *room) Do(f func()) {
	r.mu.Lock()
	defer r.mu.Unlock()
	f()
}

type talker struct{ asked chan banter.Scene }

func (t talker) Answer(ctx context.Context, s *banter.Scene) banter.Reply {
	r := banter.Reflexes{}.Answer(ctx, s)
	t.asked <- *s
	return r
}

// Whoever insults a bot is hunted by it, and hears about it when it got them.
func TestBotsTakeItPersonally(t *testing.T) {
	t.Parallel()
	r := &room{}
	who := talker{make(chan banter.Scene, 10)}
	m := newMatch(r, game.NewWorld(5), &Config{Seed: 5, Bots: 3, Talker: who})
	if _, err := m.Join(1); err != nil {
		t.Fatal(err)
	}
	m.world.Play(1, "Bean")
	step := func() {
		r.mu.Lock()
		defer r.mu.Unlock()
		m.Step()
	}
	said := func(by game.PlayerID) (lines []string) {
		r.mu.Lock()
		defer r.mu.Unlock()
		for _, message := range r.messages {
			if c := message.GetChat(); c.GetPlayer() == uint32(by) && c.GetText() != "" {
				lines = append(lines, c.GetText())
			}
		}
		return lines
	}
	for range 2 * rules.TickRate {
		step()
	}
	insulted := m.crew.bots[1]
	data, err := proto.Marshal(&pb.ClientMessage{Payload: &pb.ClientMessage_Say{Say: &pb.Say{Text: insulted.name + " is a noob"}}})
	if err != nil {
		t.Fatal(err)
	}
	r.Do(func() { m.Receive(1, data) })
	for len(who.asked) == 0 {
		step()
	}
	if s := <-who.asked; s.Near != insulted.name || s.To != "Bean" || len(s.Bots) != 2 {
		t.Fatalf("asked about %+v", s)
	}
	for hates := false; !hates; {
		r.Do(func() { hates = insulted.head.Feels(1) == bots.Hate })
	}
	for range longestTyped + 1 {
		step()
	}
	before := said(insulted.id)
	if len(before) == 0 {
		t.Fatal("it swallowed that")
	}
	r.Do(func() { m.witness(game.News{Victim: 1, By: game.Blame{Player: insulted.id}}) })
	for range longestTyped + 1 {
		step()
	}
	if after := said(insulted.id); len(after) != len(before)+1 {
		t.Errorf("no last word: %q", after)
	}
	if insulted.head.Feels(1) != bots.Nothing {
		t.Error("it is never enough")
	}
	// Whoever comes back finds the same enemies.
	r.Do(func() {
		m.Leave(1)
		if _, err = m.Join(2); err != nil {
			t.Error(err)
		}
		m.world.Play(2, "Bean")
		m.recognize(2)
	})
	if known := m.parlor.memory.Of(insulted.name, "Bean"); insulted.head.Feels(2) != bots.Hate || known.Killed != 1 || len(known.Notes) != 1 {
		t.Errorf("feels %v, knows %+v", insulted.head.Feels(2), known)
	}
}
