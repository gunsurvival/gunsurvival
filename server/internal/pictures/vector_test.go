package pictures

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRendersDrawings(t *testing.T) {
	t.Parallel()
	files, err := filepath.Glob("../../../client/src/assets/icons/*.svg")
	if err != nil || len(files) == 0 {
		t.Fatal(files, err)
	}
	s := NewStore(Painter{}, Rasterize)
	for _, f := range files {
		source, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		p, err := s.Render(t.Context(), string(source))
		if err != nil || p.Width < 100 && p.Height < 100 {
			t.Error(filepath.Base(f), p, err)
		}
		if dir := os.Getenv("RENDERED"); dir != "" {
			_ = os.WriteFile(filepath.Join(dir, strings.TrimSuffix(filepath.Base(f), ".svg")+".png"), s.images[p.ID], 0o600)
		}
	}
}

func TestRefusesWhatIsNoDrawing(t *testing.T) {
	t.Parallel()
	s := NewStore(Painter{}, Rasterize)
	for _, source := range []string{
		"", "hello", "<svg></svg>",
		`<svg viewBox="0 0 10 10"></svg>`,
		`<svg viewBox="0 0 10 10"><path d="M0 0L1e30 5"/></svg>`,
		`<svg viewBox="0 0 10 10"><path d="M0 0L1.e9 5"/></svg>`,
		`<svg viewBox="0 0 10 10"><circle cx="5" cy="5" r="inf" stroke="#000"/></svg>`,
		`<svg viewBox="0 0 10 10"><path d="M0 0L`,
		`<svg viewBox="0 0 10 10"><circle cx="5" cy="5" r="4" stroke="#000" stroke-dasharray="0.0001"/></svg>`,
	} {
		if p, err := s.Render(t.Context(), source); err == nil {
			t.Errorf("%q became %v", source, p)
		}
	}
}
