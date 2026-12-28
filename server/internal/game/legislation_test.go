package game

import (
	"fmt"
	"testing"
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
	if _, err := w.Enact(slowLaw("Snails"), "Bean", 1); err != nil {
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
		if _, err := w.Enact(slowLaw(fmt.Sprintf("Law %d", i)), "Bean", 1); err != nil {
			t.Fatal(err)
		}
	}
	laws := w.Rulings()
	if len(laws) != MaxLaws || laws[0].Name != "Law 1" {
		t.Errorf("%d laws, the oldest is %q", len(laws), laws[0].Name)
	}
}
