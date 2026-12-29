package bots

import (
	"github.com/gunsurvival/gunsurvival/server/internal/game"
	"github.com/gunsurvival/gunsurvival/server/internal/rules"
)

// Feeling is how a bot stands to one player.
type Feeling int

const (
	Nothing Feeling = iota
	// Hate looks for them everywhere, and enjoys it.
	Hate
	// Love does not shoot them, and stays around.
	Love
	// Fear runs.
	Fear
)

type mood struct {
	feeling Feeling
	until   int
}

const (
	revenge = 40 * rules.TickRate
	partyAt = 90 // ticks
)

// Feel changes how it stands to somebody for some ticks.
func (b *Bot) Feel(about game.PlayerID, f Feeling, ticks int) {
	if f == Nothing {
		delete(b.moods, about)
		return
	}
	b.moods[about] = mood{f, b.tick + ticks}
}

// Feels is how it stands to somebody now.
func (b *Bot) Feels(about game.PlayerID) Feeling {
	m := b.moods[about]
	if m.until <= b.tick {
		return Nothing
	}
	return m.feeling
}

// Type keeps its hands on the keyboard for some ticks, if nobody shoots at it.
func (b *Bot) Type(ticks int) { b.typing = b.tick + ticks }

// Killed is for when it did.
func (b *Bot) Killed(victim game.PlayerID) {
	hated := b.Feels(victim) == Hate
	if hated {
		b.Feel(victim, Nothing, 0)
	}
	if hated || b.maybe(0.5*b.who.cheeky) {
		b.party = b.tick + partyAt
		b.grave = b.lastSeen(victim)
	}
}

// Died is for when somebody killed it. Some take that personally.
func (b *Bot) Died(killer game.PlayerID) {
	switch {
	case b.Feels(killer) == Love:
		b.Feel(killer, Hate, 2*revenge)
	case b.maybe(0.2 + 0.5*b.who.nerve):
		b.Feel(killer, Hate, revenge)
	default:
	}
}
