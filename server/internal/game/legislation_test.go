package game

import (
	"fmt"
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
