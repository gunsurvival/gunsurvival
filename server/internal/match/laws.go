package match

import (
	"maps"
	"unicode/utf8"

	"github.com/gunsurvival/gunsurvival/netcode"
	pb "github.com/gunsurvival/gunsurvival/server/gen/gunsurvival/v1"
	"github.com/gunsurvival/gunsurvival/server/internal/game"
	"github.com/gunsurvival/gunsurvival/server/internal/law"
	"github.com/gunsurvival/gunsurvival/server/internal/pull"
	"github.com/gunsurvival/gunsurvival/server/internal/rules"
)

const (
	// ceremony is how long the world stands still for everybody to read a new law. Clients have
	// their part in client/src/ui/decree.ts.
	ceremony = 12 * rules.TickRate
	// curtain is after how much of it nobody sees the world any more.
	curtain      = rules.TickRate
	maxWish      = 300 // characters
	fewestLetter = 3
)

// match is also the [pull.Game].

func (m *match) Situation() pull.Situation {
	var now pull.Situation
	for _, s := range m.world.Seats() {
		if s.Name != "" {
			now.Players = append(now.Players, s.Name)
		}
	}
	for _, r := range m.world.Rulings() {
		now.Laws = append(now.Laws, pull.Law{ID: r.ID, AuthorID: uint32(r.AuthorID), Author: r.Author, Source: r.Source})
	}
	return now
}

// Enact stops the world first, so that everybody sees it as it was, and puts the law in
// force when their screens are dark. A repaired law is no news.
func (m *match) Enact(r *pull.Request, v pull.Verdict, done func(string, error)) {
	enact := func() {
		ruling, err := m.world.Enact(v.Source, r.Author, game.PlayerID(r.AuthorID), v.Instead)
		if err != nil {
			m.world.Halt(0)
			done("", err)
			return
		}
		m.requests[ruling.ID] = r
		m.tellRules() // before the news about it, which name the law
		done(ruling.Name, nil)
	}
	if r.Failure != nil {
		enact()
		return
	}
	r.State = pull.Enacting
	m.Tell(r)
	m.world.Halt(ceremony)
	m.enact, m.enactIn = enact, curtain
}

func (m *match) Refund(r *pull.Request) { m.world.Pay(game.PlayerID(r.AuthorID), r.Cost) }

func (m *match) Tell(r *pull.Request) { m.broadcast(pullMessage(r)) }

func pullMessage(r *pull.Request) *pb.ServerMessage {
	states := [...]pb.PullRequest_State{
		pull.Open: pb.PullRequest_STATE_OPEN, pull.Reviewing: pb.PullRequest_STATE_REVIEWING, pull.Merged: pb.PullRequest_STATE_MERGED,
		pull.Closed: pb.PullRequest_STATE_CLOSED, pull.Reverted: pb.PullRequest_STATE_REVERTED,
		pull.Enacting: pb.PullRequest_STATE_ENACTING,
	}
	return &pb.ServerMessage{Payload: &pb.ServerMessage_PullRequest{PullRequest: &pb.PullRequest{
		Id: r.ID, AuthorId: r.AuthorID, Author: r.Author, Text: r.Text, State: states[r.State], Comment: r.Comment, Law: r.Law, Ideas: r.Ideas,
	}}}
}

func (m *match) propose(id game.PlayerID, text string) {
	text = law.CleanText(text, maxWish)
	name := m.world.NameOf(id)
	if name == "" || utf8.RuneCountInString(text) < fewestLetter || !m.desk.CanOpen(uint32(id)) || !m.world.Pay(id, -m.lawCost) {
		return
	}
	m.desk.Open(uint32(id), name, text, m.lawCost)
}

// tellLaws passes on what the laws did in this tick.
func (m *match) tellLaws() {
	for _, broken := range m.world.TakeBroken() {
		if r := m.requests[broken.Ruling.ID]; r != nil {
			delete(m.requests, broken.Ruling.ID)
			m.desk.Fail(r, pull.Failure{Source: broken.Ruling.Source, Reason: broken.Reason})
		}
	}
	m.tellRules()
	if fresh := m.world.TakeWords(); len(fresh) > 0 {
		m.broadcast(&pb.ServerMessage{Payload: &pb.ServerMessage_Words{Words: wordsOf(fresh)}})
	}
	shouts, notices := m.world.TakeTalk()
	for _, s := range shouts {
		m.broadcast(&pb.ServerMessage{Payload: &pb.ServerMessage_Talk{Talk: &pb.Talk{
			Player: uint32(s.Player), Beast: s.Thing & maxID, Text: s.Text, Seconds: float64(s.Ticks) / rules.TickRate,
		}}})
	}
	for _, s := range m.world.TakeStatuses() {
		m.send(netcode.PlayerID(s.Player), &pb.ServerMessage{Payload: &pb.ServerMessage_Status{Status: &pb.Status{Law: s.Law, Text: s.Text}}})
	}
	for _, text := range notices {
		m.broadcast(&pb.ServerMessage{Payload: &pb.ServerMessage_Talk{Talk: &pb.Talk{Text: text}}})
	}
}

func (m *match) tellRules() {
	if m.world.TakeRulesChanged() {
		inForce := map[uint32]bool{}
		for _, r := range m.world.Rulings() {
			inForce[r.ID] = true
		}
		maps.DeleteFunc(m.requests, func(id uint32, _ *pull.Request) bool { return !inForce[id] })
		m.broadcast(&pb.ServerMessage{Payload: &pb.ServerMessage_Rulebook{Rulebook: m.rulebook()}})
	}
}

func wordsOf(all []game.Word) *pb.Words {
	words := &pb.Words{Words: map[uint32]string{}}
	for _, w := range all {
		words.Words[uint32(w.Number)] = w.Text //nolint:gosec // fits into a byte
	}
	return words
}

func (m *match) rulebook() *pb.Rulebook {
	b := m.world.Book()
	book := &pb.Rulebook{
		Tuning: map[uint32]float64{}, Looks: b.Looks, Flat: b.Flat, Bare: b.Bare,
		Screen: &pb.Screen{Turn: b.Screen.Turn, Flip: b.Screen.Flip, Zoom: b.Screen.Zoom, Filter: b.Screen.Filter, Color: b.Screen.Color, Wobble: b.Screen.Wobble},
	}
	for i, v := range b.Numbers() {
		if v != m.numbers[i] {
			book.Tuning[uint32(i)] = v
		}
	}
	for _, r := range m.world.Rulings() {
		book.Laws = append(book.Laws, &pb.Law{Id: r.ID, Icon: r.Icon, Name: r.Name, Text: r.Text, Clauses: r.Clauses, Author: r.Author, AuthorId: uint32(r.AuthorID), SecondsLeft: m.world.SecondsLeft(r)})
	}
	for kind, look := range &b.GunLooks {
		if look != (law.GunLook{}) {
			book.Guns = append(book.Guns, &pb.GunLook{Kind: uint32(kind), Name: look.Called(), Held: look.Held, Bullet: look.Bullet})
		}
	}
	for kind := range rules.GunKind(rules.MaxGuns) {
		if m.world.HeldBack(kind) {
			book.HeldBack = append(book.HeldBack, uint32(kind))
		}
	}
	for kind := range b.Creatures {
		if c := &b.Creatures[kind]; c.Changed {
			book.Creatures = append(book.Creatures, &pb.CreatureLook{
				Kind: uint32(kind), Name: c.Called(), Look: c.Look, Radius: c.Radius, Turns: c.Turns,
			})
		}
	}
	return book
}
