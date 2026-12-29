package match

import (
	"slices"
	"testing"

	"github.com/gunsurvival/gunsurvival/server/internal/game"
	"github.com/gunsurvival/gunsurvival/server/internal/pull"
	"github.com/gunsurvival/gunsurvival/server/internal/rules"
)

const wish = `name = "Heavy air"
text = "Everybody walks slowly."
icon = "🪨"
clauses = ["Rolling still works."]
guns = {"egg_gun": {"base": "uzi", "title": "Súng trứng"}, "mud_gun": {"base": "uzi"}}

def on_start():
    pass
`

func TestTheWorldStopsBeforeANewLaw(t *testing.T) {
	t.Parallel()
	h := &host{}
	m := newMatch(h, game.NewWorld(5), Config{})
	r := &pull.Request{ID: 7, Author: "Bean", Text: "slow"}
	ends := 0
	done := func(name string, err error) {
		ends++
		if err != nil || name != "Heavy air" {
			t.Fatalf("%q, %v", name, err)
		}
	}
	m.Enact(r, pull.Verdict{Source: wish}, done)
	if r.State != pull.Enacting || len(m.world.Rulings()) != 0 {
		t.Fatal("the law came before the announcement")
	}
	for range curtain + 1 {
		m.Step()
	}
	if halted := m.world.Halted(); halted < 6*rules.TickRate || halted > 12*rules.TickRate {
		t.Errorf("%d ticks to read it", halted)
	}
	laws := m.rulebook().GetLaws()
	if ends != 1 || len(laws) != 1 || !slices.Equal(laws[0].GetClauses(), []string{"Rolling still works."}) {
		t.Fatalf("ended %d times with %v", ends, laws)
	}

	if guns := m.rulebook().GetGuns(); len(guns) != 2 || guns[0].GetName() != "Súng trứng" || guns[1].GetName() != "mud gun" {
		t.Errorf("guns %v", guns)
	}

	// Nobody has to stand still for a repair, nor for a law that is broken.
	repaired := &pull.Request{ID: 8, Failure: &pull.Failure{}}
	m.Enact(repaired, pull.Verdict{Source: wish}, done)
	if ends != 2 || repaired.State == pull.Enacting {
		t.Fatal("a repair is no news")
	}
	failed := false
	m.Enact(&pull.Request{ID: 9}, pull.Verdict{Source: "nonsense("}, func(_ string, err error) { failed = err != nil })
	for range curtain + 1 {
		m.Step()
	}
	if !failed {
		t.Fatal("put nonsense in force")
	}
}
