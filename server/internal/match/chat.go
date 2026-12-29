package match

import (
	pb "github.com/gunsurvival/gunsurvival/server/gen/gunsurvival/v1"
	"github.com/gunsurvival/gunsurvival/server/internal/game"
	"github.com/gunsurvival/gunsurvival/server/internal/rules"
)

const (
	maxLine = 100 // characters
	// Each line takes a player so long, and they may be so far ahead of that.
	lineTicks  = 2 * rules.TickRate
	aheadTicks = 4 * lineTicks
	// muteTicks is how long nobody hears a player who talked too much.
	muteTicks   = 5 * rules.TickRate
	tooManyWord = "429 Too Many Requests"
)

// voice is how much a player said lately, in ticks of the match.
type voice struct{ busyUntil, mutedUntil int }

// say passes a line on to everybody. Whoever floods the chat says something else instead,
// and then nothing for a while.
//
// @return whether that is what everybody heard.
func (m *match) say(id game.PlayerID, text string) (heard bool) {
	text = cleanLine(text, maxLine)
	v := m.voices[id]
	if text == "" || m.world.NameOf(id) == "" || m.tick < v.mutedUntil {
		return false
	}
	heard = true
	v.busyUntil = max(v.busyUntil, m.tick) + lineTicks
	if v.busyUntil > m.tick+aheadTicks {
		text, heard = tooManyWord, false
		v = voice{mutedUntil: m.tick + muteTicks}
	}
	m.voices[id] = v
	m.broadcast(&pb.ServerMessage{Payload: &pb.ServerMessage_Chat{Chat: &pb.Chat{Player: uint32(id), Text: text}}})
	return heard
}
