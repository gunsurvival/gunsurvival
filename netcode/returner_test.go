package netcode

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"slices"
	"testing"
	"testing/synctest"
	"time"
)

// patient writes down what the room told it.
type patient struct{ calls []string }

func (g *patient) Join(PlayerID) ([]byte, error)   { return g.note("join"), nil }
func (g *patient) Leave(PlayerID)                  { g.note("leave") }
func (*patient) Receive(PlayerID, []byte)          {}
func (*patient) Patience() time.Duration           { return time.Minute }
func (g *patient) Away(PlayerID)                   { g.note("away") }
func (g *patient) Return(PlayerID) ([]byte, error) { return g.note("return"), nil }
func (g *patient) note(what string) []byte         { g.calls = append(g.calls, what); return []byte(what) }

type line struct {
	toClient chan []byte
	cut      context.Context //nolint:containedctx // it is the connection
}

func (l line) Read(ctx context.Context) (Frame, error) {
	select {
	case <-l.cut.Done():
		return Frame{}, errors.New("cut")
	case <-ctx.Done():
		return Frame{}, ctx.Err()
	}
}
func (l line) SendMessage(_ context.Context, data []byte) error { l.toClient <- data; return nil }
func (line) SendPacket(context.Context, []byte) error           { return nil }

func TestReturn(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		g := &patient{}
		room := NewRoom(func(Host) Game { return g })
		connect := func(ticket string) (id PlayerID, next string, cut func()) {
			ctx, cancel := context.WithCancel(t.Context())
			l := line{toClient: make(chan []byte, 9), cut: ctx}
			go Serve(t.Context(), l, room, ticket, slog.New(slog.DiscardHandler))
			var h hello
			if err := json.Unmarshal(<-l.toClient, &h); err != nil {
				t.Fatal(err)
			}
			<-l.toClient // the welcome
			return h.Player, h.Ticket, func() { cancel(); synctest.Wait() }
		}
		expect := func(calls ...string) {
			t.Helper()
			synctest.Wait()
			if !slices.Equal(g.calls, calls) {
				t.Fatalf("got %v, want %v", g.calls, calls)
			}
			g.calls = nil
		}

		id, first, cut := connect("")
		cut()
		expect("join", "away")
		time.Sleep(50 * time.Second)
		again, second, cut := connect(first)
		expect("return")
		time.Sleep(time.Minute)
		expect() // the first absence is over
		// A page that reloads faster than its old connection ends.
		reloaded, third, cutReloaded := connect(second)
		expect("return")
		cut()
		expect()
		if again != id || reloaded != id {
			t.Fatalf("player %d came back as %d and %d", id, again, reloaded)
		}
		if other, _, cutOther := connect(second); other == id {
			t.Fatal("a ticket worked twice")
		} else {
			cutOther()
		}
		expect("join", "away")
		cutReloaded()
		time.Sleep(2 * time.Minute)
		expect("away", "leave", "leave")
		if late, _, cutLate := connect(third); late == id {
			t.Fatal("a seat that is gone came back")
		} else {
			cutLate()
		}
	})
}
