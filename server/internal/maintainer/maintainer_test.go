package maintainer

import (
	"path"
	"strings"
	"testing"

	"github.com/gunsurvival/gunsurvival/server/internal/trial"
)

// The examples teach how to write laws, so they have to be good ones.
func TestExamplesPass(t *testing.T) {
	t.Parallel()
	files, err := examples.ReadDir("examples")
	if err != nil || len(files) == 0 {
		t.Fatal(files, err)
	}
	for _, f := range files {
		t.Run(f.Name(), func(t *testing.T) {
			t.Parallel()
			source, err := examples.ReadFile(path.Join("examples", f.Name()))
			if err != nil {
				t.Fatal(err)
			}
			if r := trial.Run(trial.Case{Law: string(source)}); !r.OK() {
				t.Error(r)
			}
		})
	}
}

func TestInstructionsHaveEverything(t *testing.T) {
	t.Parallel()
	text := instructions()
	for _, part := range []string{"player_speed: now 300", "on_bullet_end(", "teleport(x, y)", "hot potato", "duck_gun", "\"wander\"", "free_place"} {
		if !strings.Contains(strings.ToLower(text), strings.Trim(part, "\"")) {
			t.Errorf("no %s", part)
		}
	}
	t.Logf("%d bytes", len(text))
}

func TestIdeasLeaveOutNonsense(t *testing.T) {
	t.Parallel()
	got := ideasOf(" Ducks everywhere| ||Ice |" + strings.Repeat("long ", 40) + "|one too many")
	if len(got) != 3 || got[0] != "Ducks everywhere" || got[1] != "Ice" || len(got[2]) > 80 {
		t.Errorf("%q", got)
	}
}
