package bots

import (
	"testing"

	"github.com/gunsurvival/gunsurvival/server/internal/game"
	"github.com/gunsurvival/gunsurvival/server/internal/rules"
)

func TestBotsGetAroundAndFight(t *testing.T) {
	t.Parallel()
	w := game.NewWorld(3)
	const many = 6
	heads := map[game.PlayerID]*Bot{}
	for id := game.PlayerID(1); id <= many; id++ {
		w.Join(id)
		w.Play(id, Names[id])
		heads[id] = New(uint32(id))
	}
	walked, last, deaths := 0.0, map[game.PlayerID]rules.Place{}, 0
	const seconds = 120
	for range seconds * rules.TickRate {
		for id := game.PlayerID(1); id <= many; id++ {
			look := func() *game.View { return w.See(id) }
			w.Apply(id, heads[id].Play(look, w.Map), 0)
			at := w.See(id).Self.Place
			if d := at.Distance(last[id]); d < 50 {
				walked += d
			}
			last[id] = at
		}
		w.Step()
		news, _ := w.TakeNews()
		deaths += len(news)
	}
	if speed := walked / seconds / many; speed < 120 || deaths < 5 {
		t.Errorf("%.0f units per second, %d deaths", speed, deaths)
	}
}
