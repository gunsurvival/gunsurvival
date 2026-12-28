package game

import (
	"slices"
	"testing"

	"github.com/mlange-42/ark/ecs"

	"github.com/gunsurvival/gunsurvival/server/internal/rules"
)

func (w *World) living(kind BeastKind) (found []ecs.Entity) {
	for q := w.beasts.Query(); q.Next(); {
		if _, _, b, _ := q.Get(); b.Kind == kind {
			found = append(found, q.Entity())
		}
	}
	return found
}

func (w *World) add(t *testing.T, kind BeastKind, at rules.Place) ecs.Entity {
	t.Helper()
	w.newBeast(kind, at)
	w.flush()
	found := w.living(kind)
	if len(found) != 1 {
		t.Fatalf("%d of creature %d", len(found), kind)
	}
	return found[0]
}

func (w *World) lying(kind ItemKind) (found []Item) {
	for q := w.items.Query(); q.Next(); {
		if _, _, i := q.Get(); i.Kind == kind {
			found = append(found, *i)
		}
	}
	return found
}

func far(from rules.Place) rules.Place { return rules.Place{X: from.X + 1200, Y: from.Y} }

func TestAGopherSplitsAndOneHasTheRuntime(t *testing.T) {
	t.Parallel()
	w := newDuel(300)
	gopher := w.add(t, Gopher, far(w.at(shooter)))
	w.onShot.Get(gopher).React(w, gopher, Blame{Player: shooter})
	w.flush()
	parts := w.living(Goroutine)
	if len(parts) != goroutines || len(w.living(Gopher)) != 0 {
		t.Fatalf("%d goroutines", len(parts))
	}
	for _, e := range parts {
		w.hurt(e, 1000, Blame{Player: shooter})
	}
	w.flush()
	if got := w.lying(RuntimeItem); len(got) != 1 || got[0].Runtime != Golang {
		t.Fatalf("dropped %+v", got)
	}
}

func TestJavaCollectsGarbageAndGivesItBack(t *testing.T) {
	t.Parallel()
	w := newDuel(300)
	at := far(w.at(shooter))
	java := w.add(t, Cup, at)
	w.dropItem(rules.Place{X: at.X + 150, Y: at.Y}, Item{Kind: MedkitItem})
	run(w, 2*rules.TickRate)
	if len(w.lying(MedkitItem)) != 0 {
		t.Fatal("the medkit still lies there")
	}
	w.hurt(java, 1000, Blame{})
	w.flush()
	if len(w.lying(MedkitItem)) != 1 || len(w.lying(RuntimeItem)) != 1 {
		t.Fatal("Java kept something")
	}
}

func TestTheCrabBorrowsTheGun(t *testing.T) {
	t.Parallel()
	w := newDuel(1000)
	w.handsOf(shooter).Slots[1] = rules.Held{Gun: rules.AWP, Loaded: 5}
	w.handsOf(shooter).Slot = 1
	at := w.at(shooter)
	crab := w.add(t, Crab, rules.Place{X: at.X, Y: at.Y + 100})
	run(w, rules.TickRate)
	if h := w.handsOf(shooter); h.Held().Gun != rules.Revolver || h.Slots[1].Gun != rules.NoGun {
		t.Fatalf("hands are %+v", h)
	}
	w.hurt(crab, 1000, Blame{})
	w.flush()
	if got := w.lying(GunItem); len(got) != 1 || got[0].Held != (rules.Held{Gun: rules.AWP, Loaded: 5}) {
		t.Fatalf("got back %+v", got)
	}
}

func TestPHPIsNotDead(t *testing.T) {
	t.Parallel()
	w := newDuel(300)
	elephant := w.add(t, Elephant, far(w.at(shooter)))
	for death := 1; death <= 2; death++ {
		w.hurt(elephant, 1000, Blame{})
		w.flush()
		if alive := len(w.living(Elephant)) == 1; alive != (death == 1) {
			t.Fatalf("after death %d: alive is %v", death, alive)
		}
	}

	w.install(w.seat(target).entity, PHP, w.at(target))
	w.hurt(w.seat(target).entity, 1000, Blame{Player: shooter})
	if w.healthOf(target) != 1 || w.See(target).Self.Runtime != NoRuntime {
		t.Fatalf("health %d, runtime %d", w.healthOf(target), w.See(target).Self.Runtime)
	}
	run(w, rebornTicks+1)
	w.hurt(w.seat(target).entity, 1000, Blame{Player: shooter})
	if w.healthOf(target) != 0 {
		t.Fatal("PHP cannot be killed at all")
	}
}

func TestAGoroutineLooksLikeItsOwner(t *testing.T) {
	t.Parallel()
	w := newDuel(300)
	w.install(w.seat(shooter).entity, Golang, w.at(shooter))
	w.Apply(shooter, Input{Power: true}, 0)
	run(w, 20)
	seen := w.See(target).Players
	if len(seen) != 2 || seen[0].Looks != shooter || seen[1].Looks != shooter || seen[0].ID == seen[1].ID {
		t.Fatalf("the target sees %+v", seen)
	}
	w.Leave(shooter)
	run(w, 5)
	if len(w.See(target).Players) != 0 {
		t.Fatal("the decoy of somebody who left is still seen")
	}
}

func TestNodeInstallsACrateThatHoldsNothing(t *testing.T) {
	t.Parallel()
	w := newDuel(600)
	w.install(w.seat(shooter).entity, Node, w.at(shooter))
	w.Apply(shooter, Input{Power: true}, 0)
	w.Apply(shooter, Input{Power: true}, 0) // too soon for another
	if crates := w.See(shooter).Crates; len(crates) != 1 {
		t.Fatalf("%d crates", len(crates))
	}
	for q := w.crates.Query(); q.Next(); {
		e := q.Entity()
		w.later(func() { w.hurt(e, 1000, Blame{}) })
	}
	w.flush()
	w.Step()
	if len(w.See(shooter).Crates) != 0 || len(w.See(shooter).Items) != 0 {
		t.Fatal("the crate did not just vanish")
	}
}

func TestRustHurtsLessAndJavaRunsFaster(t *testing.T) {
	t.Parallel()
	w := newDuel(300)
	w.install(w.seat(target).entity, Rust, w.at(target))
	w.hurt(w.seat(target).entity, 20, Blame{})
	if got := w.healthOf(target); got != 87 {
		t.Errorf("health is %d", got)
	}
	w.install(w.seat(shooter).entity, Java, w.at(shooter))
	from, other := w.at(shooter), w.at(target)
	w.act(shooter, rules.Input{MoveY: 1})
	w.act(target, rules.Input{MoveY: 1})
	if w.at(shooter).Y-from.Y <= w.at(target).Y-other.Y {
		t.Error("coffee does nothing")
	}
}

func TestARuntimeIsTradedOnRequestAndLostWithTheLife(t *testing.T) {
	t.Parallel()
	w := newDuel(1000)
	w.put(shooter, rules.Place{X: 300, Y: 300}) // not where they come back
	e := w.seat(shooter).entity
	w.install(e, Rust, w.at(shooter))
	w.dropItem(w.at(shooter), runtimeItem(Java))
	run(w, 3)
	if w.player.Get(e).runtime != Rust {
		t.Fatal("traded without asking")
	}
	w.Apply(shooter, Input{Use: true}, 0)
	w.Step()
	if w.player.Get(e).runtime != Java || !w.handsOf(shooter).Fast {
		t.Fatal("not traded")
	}
	if !slices.Contains(w.lootOf(e), runtimeItem(Java)) {
		t.Fatal("the grave gets no runtime")
	}
	w.hurt(e, 1000, Blame{})
	run(w, respawnTicks+1)
	if w.player.Get(e).runtime != NoRuntime || w.handsOf(shooter).Fast {
		t.Fatal("the runtime survived")
	}
}
