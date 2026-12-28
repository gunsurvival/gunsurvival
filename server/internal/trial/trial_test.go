package trial

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLawsThatWork(t *testing.T) {
	t.Parallel()
	files, _ := filepath.Glob("testdata/*.star")
	if len(files) == 0 {
		t.Fatal("no laws")
	}
	for _, file := range files {
		t.Run(filepath.Base(file), func(t *testing.T) {
			t.Parallel()
			source, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			r := Run(Case{Law: string(source)})
			t.Log(r)
			if !r.OK() {
				t.Fail()
			}
		})
	}
}

func TestBadLaws(t *testing.T) {
	t.Parallel()
	const head = "icon = \"🧪\"; name = \"x\"\ntext = \"y\"\n"
	for name, c := range map[string]struct{ source, problem string }{
		"syntax":           {head + "def on_tick(:", "got ':'"},
		"unknown setting":  {head + "world = {\"gravity\": 3}", "world.gravity: there is no such setting"},
		"out of range":     {head + "guns = {\"ak47\": {\"damage\": 1e9}}", "outside of"},
		"unknown hook":     {head + "def on_jump(p): pass", "nothing calls that"},
		"no name":          {"text = \"y\"", "name: missing"},
		"fails":            {head + "def on_tick(): players()[0].foo()", "foo"},
		"never ends":       {head + "def on_tick():\n  while True: pass", "too many steps"},
		"everybody dies":   {head + "def on_tick():\n  for p in players(): p.kill()", "dead"},
		"nobody can walk":  {head + "def on_tick():\n  for p in players(): p.freeze(5)", "get anywhere"},
		"touches the file": {head + "x = players()", "only functions such as on_start"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if r := Run(Case{Law: c.source}); r.OK() || !strings.Contains(r.String(), c.problem) {
				t.Errorf("got %s", r)
			}
		})
	}
}
