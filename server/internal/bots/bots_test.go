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
			w.Apply(id, heads[id].Play(look, w.Map, &w.Book().Tuning), 0)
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

// A pack with nothing but claws has to run after the others.
func TestBotsWithClawsHunt(t *testing.T) {
	t.Parallel()
	w, step := inForce(t, `
guns = {"claw": {"base": "revolver", "title": "Claw", "damage": 50, "speed": 1000, "life": 0.16, "size": 36, "endless": 1}}

def on_spawn(p):
    if p.team == 0:
        state["count"] = state.get("count", 0) + 1
        p.team = 1 + state["count"] % 2
    if p.team == 2:
        p.pace = 1.3
        p.disarm()
        p.give("claw")
    else:
        p.beacon = "PREY"

def on_pickup(p, thing):
    on_spawn(p)

def on_hit(target, attacker, damage, gun):
    return damage if gun == "claw" else 0
`)
	clawed := 0
	for range 60 * rules.TickRate {
		step()
		news, _ := w.TakeNews()
		for _, n := range news {
			if n.By.Player != 0 {
				clawed++
			}
		}
	}
	if clawed < 12 {
		t.Errorf("only %d clawed", clawed)
	}
}

// Whoever is well cannot take a medkit, and must not wait on it for ever.
func TestBotsLeaveWhatTheyCannotTake(t *testing.T) {
	t.Parallel()
	w, step := inForce(t, `
world = {"respawn": 1}

def on_spawn(p):
    p.team = 1
    drop("medkit", p.x, p.y)

def on_hit(target, attacker, damage, gun):
    return 0
`)
	const seconds = 20
	for range rules.TickRate {
		step()
	}
	began := map[game.PlayerID]rules.Place{}
	far := map[game.PlayerID]float64{}
	for range seconds * rules.TickRate {
		step()
		for id := game.PlayerID(1); id <= many; id++ {
			at := w.See(id).Self.Place
			if _, found := began[id]; !found {
				began[id] = at
			}
			far[id] = max(far[id], at.Distance(began[id]))
		}
	}
	for id, d := range far {
		if d < 300 {
			t.Errorf("%s got %.0f units far", Names[id], d)
		}
	}
}

const many = 8

// inForce is a world with bots and a law. What it returns lets one tick go by.
func inForce(t *testing.T, source string) (w *game.World, step func()) {
	t.Helper()
	w = game.NewWorld(3)
	heads := map[game.PlayerID]*Bot{}
	for id := game.PlayerID(1); id <= many; id++ {
		w.Join(id)
		w.Play(id, Names[id])
		heads[id] = New(uint32(id))
	}
	source = `
name = "Test"
text = "Everybody is a bot."
icon = "sprite:daemon"

def on_start():
    for p in players():
        on_spawn(p)
` + source
	if _, err := w.Enact(source, "", 0, 0); err != nil {
		t.Fatal(err)
	}
	return w, func() {
		for id, head := range heads {
			w.Apply(id, head.Play(func() *game.View { return w.See(id) }, w.Map, &w.Book().Tuning), 0)
		}
		w.Step()
	}
}
