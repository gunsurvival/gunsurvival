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

// Somebody who is hated is looked for, and a friend is left alone.
func TestBotsHaveMoods(t *testing.T) {
	t.Parallel()
	deaths := func(f Feeling) int {
		w := game.NewWorld(3)
		w.Join(1) // stands around
		w.Play(1, "Bean")
		heads := map[game.PlayerID]*Bot{}
		for id := game.PlayerID(2); id <= 4; id++ {
			w.Hire(id, Names[id])
			heads[id] = New(uint32(id))
		}
		died := 0
		for range 90 * rules.TickRate {
			for id := game.PlayerID(2); id <= 4; id++ {
				heads[id].Feel(1, f, 100)
				w.Apply(id, heads[id].Play(func() *game.View { return w.See(id) }, w.Map, &w.Book().Tuning), 0)
			}
			w.Step()
			news, _ := w.TakeNews()
			for _, n := range news {
				if n.Victim == 1 && n.By.Player != 0 {
					died++
				}
			}
		}
		return died
	}
	hated, loved := deaths(Hate), deaths(Love)
	t.Logf("hated %d, loved %d", hated, loved)
	if hated < 2 || loved > 1 {
		t.Errorf("killed %d times when hated, %d when loved", hated, loved)
	}
}

func TestBotsDoWhatALawWants(t *testing.T) {
	t.Parallel()
	const head = `
world = {"mischief": 0, "languages": 0}
creatures = {"daemon": {"count": 0}}
def on_hit(target, attacker, damage, gun):
    return 0
`
	for name, c := range map[string]struct {
		source string
		ok     func(w *game.World, ids []game.PlayerID, moved float64, shots int) bool
	}{
		"go": {"def on_bot(p):\n  return {\"go\": (1800, 1800), \"shoot\": False}", func(w *game.World, ids []game.PlayerID, _ float64, shots int) bool {
			for _, id := range ids {
				if w.See(id).Self.Distance(rules.Place{X: 1800, Y: 1800}) > 250 {
					return false
				}
			}
			return shots == 0
		}},
		"stay": {"def on_bot(p):\n  return {\"stay\": True}", func(_ *game.World, _ []game.PlayerID, moved float64, _ int) bool { return moved < 1 }},
		"hunt": {"def on_bot(p):\n  first = players()[0]\n  return {\"hunt\": first, \"near\": 0} if p != first else {\"stay\": True}", func(w *game.World, ids []game.PlayerID, _ float64, _ int) bool {
			for _, id := range ids[1:] {
				if w.See(id).Self.Distance(w.See(ids[0]).Self.Place) > 250 {
					return false
				}
			}
			return true
		}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			w := game.NewWorld(3)
			heads := map[game.PlayerID]*Bot{}
			var ids []game.PlayerID
			for id := game.PlayerID(1); id <= 4; id++ {
				w.Hire(id, Names[id])
				heads[id] = New(uint32(id))
				ids = append(ids, id)
			}
			if _, err := w.Enact("name = \"T\"\ntext = \"t\"\nicon = \"sprite:daemon\"\n"+head+c.source, "", 0, 0); err != nil {
				t.Fatal(err)
			}
			moved, shots := 0.0, map[uint32]bool{}
			for tick := range 25 * rules.TickRate {
				for _, id := range ids {
					before := w.See(id).Self.Place
					w.Apply(id, heads[id].Play(func() *game.View { return w.See(id) }, w.Map, &w.Book().Tuning), 0)
					if v := w.See(id); tick > rules.TickRate {
						moved += v.Self.Distance(before)
						for _, b := range v.Bullets {
							shots[b.ID] = true
						}
					}
				}
				w.Step()
			}
			if errs := w.Rulings()[0].Errors(); len(errs) > 0 || !c.ok(w, ids, moved, len(shots)) {
				for _, id := range ids {
					t.Log(w.See(id).Self.Place)
				}
				t.Errorf("moved %.0f, %d shots, %v", moved, len(shots), errs)
			}
		})
	}
}
