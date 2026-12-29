package game

import (
	"testing"

	"github.com/gunsurvival/gunsurvival/server/internal/rules"
)

func TestBulletsHangUntilTimeGoesOn(t *testing.T) {
	t.Parallel()
	w := newDuel(300)
	w.stopTime(w.seat(shooter), 60)
	from, victim := w.at(shooter), w.at(target)
	health := w.health.Get(w.seat(target).entity)
	full := health.Now
	w.act(target, rules.Input{MoveY: 1, Aim: 2})
	w.act(shooter, rules.Input{Shoot: true})
	run(w, 30)
	w.act(shooter, rules.Input{MoveY: 1})
	if w.at(target) != victim || w.at(shooter) == from {
		t.Error("the wrong one stands still")
	}
	if w.handsOf(target).Aim != 0 {
		t.Error("they turn around")
	}
	v := w.See(target)
	if len(v.Bullets) != 1 || v.Bullets[0].Fired || v.Bullets[0].Ended > 0 || health.Now != full || !v.Still {
		t.Fatalf("no bullet hangs in the air: %+v, health %d", v.Bullets, health.Now)
	}
	if age := w.tick - v.Bullets[0].Born; age > hangsAfter+1 {
		t.Errorf("clients see it fly on: %d ticks old", age)
	}
	run(w, 60)
	if health.Now == full || w.See(target).Still {
		t.Error("it never arrived")
	}
}

func TestTimeCannotStandStillForEver(t *testing.T) {
	t.Parallel()
	w := newDuel(300)
	still, longest := 0, 0
	for range 40 * rules.TickRate {
		w.stopTime(w.seat(shooter), 1000*rules.TickRate)
		run(w, 1)
		still++
		if w.stop.left == 0 {
			longest, still = max(longest, still), 0
		}
	}
	if longest == 0 || longest > longestStop+1 {
		t.Errorf("%d ticks at once", longest)
	}
	w.stopTime(w.seat(shooter), 60)
	w.Kill(shooter)
	run(w, 1)
	if w.stop.left > 0 {
		t.Error("it stands still for a dead player")
	}
}
