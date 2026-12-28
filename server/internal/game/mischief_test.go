package game

import (
	"testing"

	"github.com/gunsurvival/gunsurvival/server/internal/rules"
)

func TestMischiefIsAnnouncedAndComes(t *testing.T) {
	t.Parallel()
	w := NewWorld(3)
	w.Join(1)
	run(w, 2*mischiefEvery)
	if w.TakeWarning() != NoMischief {
		t.Fatal("something happens although nobody plays")
	}
	w.Play(1, "somebody")
	for range 3 * mischiefEvery {
		w.health.Get(w.seat(1).entity).Now = rules.MaxHealth
		w.Step()
		if w.TakeWarning() != NoMischief {
			run(w, mischiefWarning+1)
			if w.schedule.last == NoMischief {
				t.Fatal("announced, but nothing came")
			}
			return
		}
	}
	t.Fatal("nothing ever happens")
}

func TestAMergeConflictSwapsEverybody(t *testing.T) {
	t.Parallel()
	w := newDuel(300)
	a, b := w.at(shooter), w.at(target)
	w.start(MergeConflict)
	if w.at(shooter) != b || w.at(target) != a {
		t.Fatalf("they are at %v and %v", w.at(shooter), w.at(target))
	}
}

func TestDockerPutsEverybodyInAContainer(t *testing.T) {
	t.Parallel()
	w := newDuel(300)
	w.start(Docker)
	run(w, stillTicks)
	for id := range PlayerID(2) {
		w.act(id+1, rules.Input{})
	}
	if !w.handsOf(shooter).Boxed || !w.handsOf(target).Boxed {
		t.Fatal("somebody has no crate")
	}
}

func TestAFridayDeployRainsRockets(t *testing.T) {
	t.Parallel()
	w := newDuel(100)
	w.start(FridayDeploy)
	incoming, blasts := 0, 0
	for range rainTicks + fallTicks + 2*lingerTicks {
		w.Step()
		for q := w.happenings.Query(); q.Next(); {
			_, _, h := q.Get()
			switch h.What { //nolint:exhaustive // the others do not matter here
			case Incoming:
				incoming++
			case Explosion:
				blasts++
			default:
			}
		}
	}
	if incoming == 0 || blasts != incoming {
		t.Fatalf("%d fell and %d went off", incoming, blasts)
	}
}

func TestSomebodyIsCalledDropTable(t *testing.T) {
	t.Parallel()
	w := NewWorld(3)
	w.Join(1)
	w.Play(1, "somebody")
	awp := rules.Held{Gun: rules.AWP, Loaded: 5}
	w.handsOf(1).Slots[1] = awp            // on the back, not in the hands
	for id := PlayerID(2); id <= 3; id++ { // the second time it does nothing
		w.Join(id)
		w.Play(id, "'; drop table --")
		if got := w.TakeWarning(); (got == DropTable) != (id == 2) {
			t.Fatalf("player %d: warning %d", id, got)
		}
	}
	if h := w.handsOf(1); h.Held().Gun != rules.Revolver || h.Slots[1-h.Slot].Gun != rules.NoGun {
		t.Fatalf("still has %+v", h.Slots)
	}
	if got := w.lying(GunItem); len(got) != 1 || got[0].Held != awp {
		t.Fatalf("on the ground: %+v", got)
	}
}
