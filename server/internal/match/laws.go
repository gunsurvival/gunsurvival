package match

import (
	"fmt"
	"strings"
	"unicode/utf8"

	pb "github.com/gunsurvival/gunsurvival/server/gen/gunsurvival/v1"
	"github.com/gunsurvival/gunsurvival/server/internal/game"
	"github.com/gunsurvival/gunsurvival/server/internal/law"
	"github.com/gunsurvival/gunsurvival/server/internal/pull"
	"github.com/gunsurvival/gunsurvival/server/internal/rules"
)

const (
	lawCost      = 10
	revertCost   = 5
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
		now.Laws = append(now.Laws, pull.Law{Name: r.Name, Text: r.Text, Author: r.Author, Source: r.Source})
	}
	return now
}

func (m *match) Enact(r *pull.Request, source string) (string, error) {
	ruling, err := m.world.Enact(source, r.Author, game.PlayerID(r.AuthorID))
	if err != nil {
		return "", fmt.Errorf("enact: %w", err)
	}
	m.requests[ruling.ID] = r
	m.tellRules() // before the news about it, which name the law
	return ruling.Name, nil
}

func (m *match) Refund(r *pull.Request) { m.world.Pay(game.PlayerID(r.AuthorID), r.Cost) }

func (m *match) Tell(r *pull.Request) { m.broadcast(pullMessage(r)) }

func pullMessage(r *pull.Request) *pb.ServerMessage {
	states := [...]pb.PullRequest_State{
		pull.Open: pb.PullRequest_STATE_OPEN, pull.Reviewing: pb.PullRequest_STATE_REVIEWING, pull.Merged: pb.PullRequest_STATE_MERGED,
		pull.Closed: pb.PullRequest_STATE_CLOSED, pull.Reverted: pb.PullRequest_STATE_REVERTED,
	}
	return &pb.ServerMessage{Payload: &pb.ServerMessage_PullRequest{PullRequest: &pb.PullRequest{
		Id: r.ID, AuthorId: r.AuthorID, Author: r.Author, Text: r.Text, State: states[r.State], Comment: r.Comment, Law: r.Law,
	}}}
}

func (m *match) propose(id game.PlayerID, text string) {
	text = law.CleanText(text, maxWish)
	name := m.world.NameOf(id)
	if name == "" || utf8.RuneCountInString(text) < fewestLetter || !m.desk.CanOpen(uint32(id)) || !m.world.Pay(id, -lawCost) {
		return
	}
	m.desk.Open(uint32(id), name, text, lawCost)
}

func (m *match) revert(id game.PlayerID, ruling uint32) {
	if m.world.NameOf(id) == "" {
		return
	}
	for _, r := range m.world.Rulings() {
		if r.ID != ruling {
			continue
		}
		if r.AuthorID != id && !m.world.Pay(id, -revertCost) {
			return
		}
		m.world.Repeal(ruling)
		if request := m.requests[ruling]; request != nil {
			gone := *request
			gone.State, gone.Comment = pull.Reverted, m.world.NameOf(id)+" reverted it."
			m.Tell(&gone)
		}
		delete(m.requests, ruling)
		return
	}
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
	for _, text := range notices {
		m.broadcast(&pb.ServerMessage{Payload: &pb.ServerMessage_Talk{Talk: &pb.Talk{Text: text}}})
	}
}

func (m *match) tellRules() {
	if m.world.TakeRulesChanged() {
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
		book.Laws = append(book.Laws, &pb.Law{Id: r.ID, Icon: r.Icon, Name: r.Name, Text: r.Text, Author: r.Author, AuthorId: uint32(r.AuthorID)})
	}
	for kind, look := range &b.GunLooks {
		if look != (law.GunLook{}) {
			book.Guns = append(book.Guns, &pb.GunLook{Kind: uint32(kind), Name: strings.ReplaceAll(look.Name, "_", " "), Held: look.Held, Bullet: look.Bullet})
		}
	}
	for kind := range b.Creatures {
		if c := &b.Creatures[kind]; c.Changed {
			book.Creatures = append(book.Creatures, &pb.CreatureLook{
				Kind: uint32(kind), Name: strings.ReplaceAll(c.Name, "_", " "), Look: c.Look, Radius: c.Radius, Turns: c.Turns,
			})
		}
	}
	return book
}
