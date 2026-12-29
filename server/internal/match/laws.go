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
	// curtain is after how long nobody sees the world any more, once it stands.
	curtain = rules.TickRate
	// A law is read out as fast as one reads, a word at a time: client/src/game/reading.ts.
	fanfare      = 3.4   // seconds, around the text
	perLetter    = 0.028 // seconds
	perLine      = 8     // letters
	maxWish      = 300   // characters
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
	news := r.Failure == nil
	enact := func() {
		ruling, err := m.world.Enact(v.Source, r.Author, game.PlayerID(r.AuthorID), v.Instead)
		if err != nil {
			m.world.Halt(0)
			done("", err)
			return
		}
		if news {
			m.world.Halt(readingTime(ruling.Law))
		}
		m.requests[ruling.ID] = r
		m.tellRules() // before the news about it, which name the law
		done(ruling.Name, nil)
	}
	if !news {
		enact()
		return
	}
	r.State = pull.Enacting
	m.Tell(r)
	m.world.Halt(2 * curtain) // until it is clear how much there is to read
	m.enact, m.enactIn = enact, curtain
}

// readingTime is how long everybody needs for a law, in ticks.
func readingTime(l *law.Law) int {
	letters := 0
	for _, line := range append([]string{l.Text}, l.Clauses...) {
		letters += utf8.RuneCountInString(line) + perLine
	}
	return int((fanfare + perLetter*float64(letters)) * rules.TickRate)
}

func (m *match) Refund(r *pull.Request) { m.world.Pay(game.PlayerID(r.AuthorID), r.Cost) }

func (m *match) Tell(r *pull.Request) { m.broadcast(m.pullMessage(r)) }

func (m *match) pullMessage(r *pull.Request) *pb.ServerMessage {
	states := [...]pb.PullRequest_State{
		pull.Open: pb.PullRequest_STATE_OPEN, pull.Reviewing: pb.PullRequest_STATE_REVIEWING, pull.Merged: pb.PullRequest_STATE_MERGED,
		pull.Closed: pb.PullRequest_STATE_CLOSED, pull.Reverted: pb.PullRequest_STATE_REVERTED,
		pull.Enacting: pb.PullRequest_STATE_ENACTING,
	}
	return &pb.ServerMessage{Payload: &pb.ServerMessage_PullRequest{PullRequest: &pb.PullRequest{
		Id: r.ID, AuthorId: r.AuthorID, Author: r.Author, Text: r.Text, State: states[r.State], Comment: r.Comment, Law: r.Law, Ideas: r.Ideas,
		Halted: float64(m.world.Halted()) / rules.TickRate,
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
