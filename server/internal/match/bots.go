package match

import (
	"slices"

	"github.com/gunsurvival/gunsurvival/server/internal/bots"
	"github.com/gunsurvival/gunsurvival/server/internal/game"
	"github.com/gunsurvival/gunsurvival/server/internal/rules"
)

const (
	// firstBot is above the IDs of connections, and below those of decoys.
	firstBot = 1 << 22
	// One comes or goes in so many ticks.
	botEvery = rules.TickRate / 2
)

// crew are the bots that fill up a match.
type crew struct {
	size int // of the match, with the players
	bots []*worker
	hired,
	tick uint32
}

type worker struct {
	id   game.PlayerID
	name string
	head *bots.Bot
}

// staff lets bots come as long as there are too few players, and play. One that is not
// needed any more goes when it dies, so that nobody vanishes in front of a gun.
func (m *match) staff() {
	c := &m.crew
	if c.size == 0 {
		return
	}
	c.tick++
	if c.tick%botEvery == 0 {
		m.hire()
	}
	for _, b := range c.bots {
		m.world.Apply(b.id, b.head.Play(func() *game.View { return m.world.See(b.id) }, m.world.Map), 0)
	}
}

func (m *match) hire() {
	c := &m.crew
	connected, playing := 0, 0
	for _, s := range m.world.Seats() {
		if s.Bot {
			continue
		}
		connected++
		if s.Name != "" {
			playing++
		}
	}
	if connected == 0 { // nobody looks
		for _, b := range c.bots {
			m.world.Leave(b.id)
		}
		c.bots = nil
		return
	}
	if missing := c.size - playing - len(c.bots); missing > 0 {
		b := &worker{id: game.PlayerID(firstBot + c.hired), name: c.freeName(), head: bots.New(m.world.Seed + c.hired)}
		c.hired++
		c.bots = append(c.bots, b)
		m.world.Hire(b.id, b.name)
	} else if missing < 0 {
		if i := slices.IndexFunc(c.bots, func(b *worker) bool { return m.world.See(b.id).Self.Health == 0 }); i >= 0 {
			m.world.Leave(c.bots[i].id)
			c.bots = slices.Delete(c.bots, i, i+1)
		}
	}
}

func (c *crew) freeName() string {
	for i := range bots.Names {
		name := bots.Names[(int(c.hired)+i)%len(bots.Names)]
		if !slices.ContainsFunc(c.bots, func(b *worker) bool { return b.name == name }) {
			return name
		}
	}
	return bots.Names[0]
}
