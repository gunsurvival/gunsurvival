package game

import (
	"fmt"
	"slices"
	"testing"

	"github.com/gunsurvival/gunsurvival/server/internal/rules"
)

func slowLaw(name string) string {
	return fmt.Sprintf(`icon = "🐌"
name = %q
text = "Everybody is slow."
world = {"player_speed": 100}
`, name)
}

func TestLawsRunOut(t *testing.T) {
	t.Parallel()
	w := newDuel(1000)
	if _, err := w.Enact(slowLaw("Snails"), "Bean", 1, 0); err != nil {
		t.Fatal(err)
	}
	run(w, lawLasts-1)
	if len(w.Rulings()) != 1 || w.Book().Tuning.PlayerSpeed != 100 {
		t.Fatal("the law was over too early")
	}
	run(w, 2)
	if len(w.Rulings()) != 0 || w.Book().Tuning.PlayerSpeed != BaseBook().Tuning.PlayerSpeed {
		t.Error("the law is still in force")
	}
	stones := 0
	for q := w.graves.Query(); q.Next(); {
		if w.grave.Get(q.Entity()).Law == "Snails\ngit blame: Bean" {
			stones++
		}
	}
	if stones != 1 {
		t.Errorf("%d stones", stones)
	}
}

func TestNewLawsReplaceTheOldest(t *testing.T) {
	t.Parallel()
	w := newDuel(1000)
	for i := range MaxLaws + 1 {
		if _, err := w.Enact(slowLaw(fmt.Sprintf("Law %d", i)), "Bean", 1, 0); err != nil {
			t.Fatal(err)
		}
	}
	laws := w.Rulings()
	if len(laws) != MaxLaws || laws[0].Name != "Law 1" {
		t.Errorf("%d laws, the oldest is %q", len(laws), laws[0].Name)
	}
}

func TestLawCanTakeThePlaceOfAnother(t *testing.T) {
	t.Parallel()
	w := newDuel(1000)
	old, err := w.Enact(slowLaw("Old"), "Bean", 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = w.Enact("not a law", "Bean", 1, old.ID); err == nil || len(w.Rulings()) != 1 {
		t.Fatal("a broken law replaced one that works")
	}
	if _, err = w.Enact(slowLaw("New"), "Bean", 1, old.ID); err != nil || len(w.Rulings()) != 1 || w.Rulings()[0].Name != "New" {
		t.Error(err, w.Rulings())
	}
}

func TestPetsStayAroundAndNeverBite(t *testing.T) {
	t.Parallel()
	w := newDuel(1500)
	if _, err := w.Enact(`icon = "🐝"
name = "Bees"
text = "Bees."
creatures = {"bee": {"look": "🐝", "mind": "follow", "health": 10, "size": 24, "speed": 400, "damage": 5, "every": 0.5}}
def on_start():
    p = players()[0]
    spawn("bee", p.x + 60, p.y, owner=p)
`, "Bean", 1, 0); err != nil {
		t.Fatal(err)
	}
	bee := func() (at rules.Place) {
		for q := w.beasts.Query(); q.Next(); {
			if _, place, b, _ := q.Get(); b.owner != nil {
				at = *place
			}
		}
		return at
	}
	var walked float64
	for range 10 * rules.TickRate {
		before := bee()
		run(w, 1)
		walked += before.Distance(bee())
		if d := bee().Distance(w.at(shooter)); d > 3*followAt {
			t.Fatalf("%.0f away", d)
		}
	}
	if walked < 500 || w.healthOf(shooter) != rules.MaxHealth {
		t.Errorf("walked %.0f, health %d", walked, w.healthOf(shooter))
	}
}

func TestGuardsGoForWhoeverComesNear(t *testing.T) {
	t.Parallel()
	w := newDuel(350)
	if _, err := w.Enact(`icon = "🐕"
name = "Dog"
text = "A dog."
creatures = {"dog": {"look": "🐕", "mind": "guard", "health": 100, "size": 40, "speed": 400, "sight": 500, "damage": 10, "every": 0.5}}
def on_start():
    p = players()[0]
    spawn("dog", p.x + 60, p.y, owner=p)
`, "Bean", 1, 0); err != nil {
		t.Fatal(err)
	}
	run(w, 2*rules.TickRate)
	if w.healthOf(target) == rules.MaxHealth || w.healthOf(shooter) != rules.MaxHealth {
		t.Errorf("health %d of the visitor, %d of the owner", w.healthOf(target), w.healthOf(shooter))
	}
}

const header = `icon = "sprite:crab"
name = "Test"
text = "Test."
`

func TestWhatWasTooManyIsNobodyElse(t *testing.T) {
	t.Parallel()
	w := newDuel(1000)
	if _, err := w.Enact(header+`creatures = {"bee": {"look": "sprite:crab", "mind": "still", "health": 10}}
def on_start():
    all = [spawn("bee", 100, 100) for _ in range(125)]
    after(1, lambda: [b.remove() for b in all[120:]])
`, "Bean", 1, 0); err != nil {
		t.Fatal(err)
	}
	things := func() (n int) {
		for q := w.beasts.Query(); q.Next(); {
			n++
		}
		return n
	}
	before := things()
	if w.ecs.Alive(w.gone) {
		t.Error("gone is alive")
	}
	run(w, 2*rules.TickRate)
	if things() != before || before != maxCreatures {
		t.Errorf("%d creatures, %d before", things(), before)
	}
}

func TestTablesAndFunctionsMayShareTheirName(t *testing.T) {
	t.Parallel()
	w := newDuel(1000)
	r, err := w.Enact(header+`creatures = {"bee": {"look": "sprite:crab", "mind": "still", "health": 10}}
def on_start():
    spawn("bee", 100, 100)
    after(0.1, lambda: print(len(creatures("bee")), creatures["bee"]["health"]))
`, "Bean", 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	run(w, rules.TickRate)
	if got := r.Printed(); !slices.Equal(got, []string{"1 10"}) {
		t.Errorf("printed %q", got)
	}
}

func TestStatusIsToldOnceAndAgainAfterALostConnection(t *testing.T) {
	t.Parallel()
	w := newDuel(1000)
	r, err := w.Enact(header+`
def on_tick():
    for p in players(alive=False):
        p.status = "0 - 1"
`, "Bean", 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	told := func() (n int) {
		for range rules.TickRate {
			w.Step()
			for _, s := range w.TakeStatuses() {
				if s.Law != r.ID || s.Text != "0 - 1" {
					t.Errorf("told %+v", s)
				}
				n++
			}
		}
		return n
	}
	if n := told(); n != 2 {
		t.Errorf("told %d times", n)
	}
	w.Return(shooter)
	if n := told(); n != 1 {
		t.Errorf("told %d times after a return", n)
	}
	w.repeal(r.ID)
	told()
	if len(w.seat(shooter).status) != 0 {
		t.Error("the status outlives the law")
	}
}

func TestChangesLeaveAloneWhatTheyAreNotAbout(t *testing.T) {
	t.Parallel()
	w := newDuel(1000)
	if _, err := w.Enact(header+`def on_start():
    boss = players()[0]
    boss.max_health = 700
    boss.health = 700
    every(0.5, lambda: change(world={"player_speed": randint(300, 500)}))
`, "Bean", 1, 0); err != nil {
		t.Fatal(err)
	}
	w.handsOf(shooter).Held().Loaded = 0
	for range 3 * rules.TickRate {
		w.act(shooter, rules.Input{})
		w.Step()
	}
	if w.handsOf(shooter).Held().Loaded == 0 {
		t.Error("nobody can reload")
	}
	if h := w.healthOf(shooter); h != 700 {
		t.Errorf("health %d", h)
	}
	w.repeal(w.Rulings()[0].ID)
	if h := w.healthOf(shooter); h != rules.MaxHealth {
		t.Errorf("health %d without the law", h)
	}
}

func TestGunsGoWithTheirLaw(t *testing.T) {
	t.Parallel()
	w := newDuel(1000)
	r, err := w.Enact(header+`world = {"looting": 0}
guns = {"banana": {"base": "ak47", "damage": 5}}
def on_start():
    players()[0].give("banana")
`, "Bean", 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	gun := w.book.Guns["banana"]
	w.dropItem(w.at(target), w.gunItem(gun))
	w.Kill(shooter)
	w.repeal(r.ID)
	w.dropItem(w.at(target), Item{Kind: GunItem, Held: rules.Held{Gun: gun, Loaded: 5}}) // a creature had it
	w.flush()
	run(w, respawnTicks+1)
	for _, held := range append(w.handsOf(shooter).Slots[:], w.handsOf(target).Slots[:]...) {
		if held.Gun != rules.NoGun && w.gun(held.Gun).Pellets == 0 {
			t.Errorf("holds gun %d, which is no more", held.Gun)
		}
	}
}
