package maintainer

import (
	"context"
	"log/slog"
	"path"
	"slices"
	"strings"
	"testing"

	"github.com/gunsurvival/gunsurvival/server/internal/pictures"
	"github.com/gunsurvival/gunsurvival/server/internal/pull"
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
	text := instructions(quickly)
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

func TestDrawsWhatALawBrings(t *testing.T) {
	t.Parallel()
	store := pictures.NewStore(pictures.Painter{}, pictures.Rasterize)
	v := &review{maintainer: New(&Config{Pictures: store, Log: slog.New(slog.DiscardHandler)}), progress: func(string) {}}
	got, _, err := v.draw(t.Context(), `pictures = {"egg": '<circle cx="100" cy="100" r="80" fill="#fff4dd"/>'}
icon = "pic:egg"
`)
	id := strings.TrimSuffix(strings.TrimPrefix(got, "\nicon = \"pic:"), "\"\n")
	if err != nil || !store.Has(id) {
		t.Errorf("%q %v", got, err)
	}
	if again, _, err := v.draw(t.Context(), got); again != got || err != nil {
		t.Error("changed a law without drawings:", again, err)
	}
	for _, bad := range []string{`icon = "pic:nobody"`, `pictures = {"a": "<text>hi</text>"}`} {
		if got, _, err := v.draw(t.Context(), bad); err == nil {
			t.Error(got)
		}
	}
}

func TestTakesItsTimeOnlyWhenAsked(t *testing.T) {
	t.Parallel()
	m := New(&Config{Log: slog.New(slog.DiscardHandler)})
	var careful []bool
	v := m.insist(t.Context(), &pull.Request{}, pull.Situation{}, nil, func(v *review) error {
		careful = append(careful, v.careful)
		if v.ponders = !v.careful; v.careful {
			v.passed = attempt{source: "good", instead: 3}
		}
		return context.DeadlineExceeded
	})
	// It ponders once, and then has as many attempts as always.
	if !slices.Equal(careful, []bool{false, true, true}) {
		t.Error(careful)
	}
	if v.Source != "good" || v.Instead != 3 {
		t.Errorf("lost what had passed: %+v", v)
	}
}
