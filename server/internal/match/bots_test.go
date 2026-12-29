package match

import (
	"testing"

	"github.com/gunsurvival/gunsurvival/server/internal/game"
	"github.com/gunsurvival/gunsurvival/server/internal/rules"
)

func TestBotsFillUpTheMatchAndMakeRoom(t *testing.T) {
	t.Parallel()
	m := newMatch(&host{}, game.NewWorld(5), &Config{Bots: 4})
	run := func(seconds int) (playing, bots int) {
		for range seconds * rules.TickRate {
			m.Step()
		}
		for _, s := range m.world.Seats() {
			if s.Name != "" {
				playing++
			}
			if s.Bot {
				bots++
			}
		}
		return playing, bots
	}
	if _, bots := run(3); bots != 0 {
		t.Errorf("%d bots play for nobody", bots)
	}
	if _, err := m.Join(1); err != nil {
		t.Fatal(err)
	}
	if playing, bots := run(4); playing != 4 || bots != 4 {
		t.Errorf("%d play, %d of them bots", playing, bots)
	}
	m.world.Play(1, "Bean")
	for _, b := range m.crew.bots {
		m.world.Kill(b.id)
	}
	if playing, bots := run(1); playing != 4 || bots != 3 {
		t.Errorf("with a player: %d play, %d of them bots", playing, bots)
	}
	m.Leave(1)
	if playing, _ := run(1); playing != 0 {
		t.Errorf("%d play for nobody", playing)
	}
}
