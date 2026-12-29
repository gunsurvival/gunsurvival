package game

import (
	"slices"
	"testing"

	"github.com/gunsurvival/gunsurvival/server/internal/rules"
)

func TestMischiefIsAnnouncedAndComes(t *testing.T) {
	t.Parallel()
	w := NewWorld(3)
	w.Join(1)
	run(w, 2*mischiefEvery)
	if len(w.TakeWarnings()) != 0 {
		t.Fatal("something happens although nobody plays")
	}
	w.Play(1, "somebody")
	for range 3 * mischiefEvery {
		w.health.Get(w.seat(1).entity).Now = rules.MaxHealth
		w.Step()
		if len(w.TakeWarnings()) != 0 {
			for range mischiefWarning + 1 {
				w.health.Get(w.seat(1).entity).Now = rules.MaxHealth
				w.Step()
			}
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
		if got := w.TakeWarnings(); slices.Contains(got, Warning{Kind: DropTable}) != (id == 2) {
			t.Fatalf("player %d: warnings %v", id, got)
		}
	}
	if h := w.handsOf(1); h.Held().Gun != rules.Revolver || h.Slots[1-h.Slot].Gun != rules.NoGun {
		t.Fatalf("still has %+v", h.Slots)
	}
	if got := w.lying(GunItem); len(got) != 1 || got[0].Held != awp {
		t.Fatalf("on the ground: %+v", got)
	}
}

func TestStopTheWorldStopsEverybodyButRust(t *testing.T) {
	t.Parallel()
	w := newDuel(300)
	w.install(w.seat(target).entity, Rust, w.at(target))
	w.start(StopTheWorld)
	go1, rust := w.at(shooter), w.at(target)
	w.act(shooter, rules.Input{MoveY: 1, Shoot: true})
	w.act(target, rules.Input{MoveY: 1})
	if w.at(shooter) != go1 || len(w.See(target).Bullets) != 0 || w.at(target) == rust {
		t.Fatal("the wrong one stands still")
	}
	run(w, stopTicks)
	w.act(shooter, rules.Input{MoveY: 1})
	if w.at(shooter) == go1 {
		t.Fatal("the world never goes on")
	}
}

func TestCookiesHealAndTellEverybody(t *testing.T) {
	t.Parallel()
	w := newDuel(DarkSight)
	w.health.Get(w.seat(target).entity).Now = 5
	w.dropItem(w.at(target), Item{Kind: CookieItem})
	w.flush()
	run(w, 2)
	if h := w.health.Get(w.seat(target).entity); h.Now != h.Max || len(w.See(shooter).Beacons) != 1 || len(w.See(target).Beacons) != 0 {
		t.Fatalf("health %d, beacons %v", h.Now, w.See(shooter).Beacons)
	}
	run(w, trackTicks)
	if len(w.See(shooter).Beacons) != 0 {
		t.Error("the cookie never expires")
	}
}

func TestInTheDarkNobodyIsSentFromFarAway(t *testing.T) {
	t.Parallel()
	w := newDuel(DarkSight + 50)
	w.start(DarkMode)
	if v := w.See(shooter); len(v.Players) != 0 || !v.Dark {
		t.Fatalf("saw %d", len(v.Players))
	}
	w.put(target, rules.Place{X: w.at(shooter).X + DarkSight - 50, Y: w.at(shooter).Y})
	if len(w.See(shooter).Players) != 1 {
		t.Fatal("saw nobody close by")
	}
	run(w, darkTicks)
	if w.See(shooter).Dark {
		t.Fatal("dark forever")
	}
}

func TestAClusterComesBackUntilAllOfItIsDown(t *testing.T) {
	t.Parallel()
	w := newDuel(300)
	w.start(KubectlApply)
	w.flush()
	kill := func(count int) {
		for _, e := range w.kindred(Pod)[:count] {
			w.hurt(e, 1000, Blame{Player: shooter})
		}
		w.flush()
	}
	kill(2)
	for range 3*restartTicks + 1 {
		for id := range PlayerID(2) {
			w.health.Get(w.seat(id + 1).entity).Now = rules.MaxHealth
		}
		w.Step()
	}
	if got := len(w.kindred(Pod)); got != replicas {
		t.Fatalf("%d pods", got)
	}
	if len(w.lying(SudoItem)) != 0 {
		t.Fatal("loot too early")
	}
	kill(replicas) // in one tick, and still only one reward
	run(w, 2*restartTicks)
	if len(w.kindred(Pod)) != 0 || len(w.lying(SudoItem)) != 1 {
		t.Fatalf("%d pods, %d rewards", len(w.kindred(Pod)), len(w.lying(SudoItem)))
	}
}

func TestABugStaysUntilItIsShotOrGivesUp(t *testing.T) {
	t.Parallel()
	w := newDuel(1000)
	at := w.at(shooter)
	bug := w.add(t, Bug, rules.Place{X: at.X, Y: at.Y + 200})
	run(w, rules.TickRate)
	if !w.See(shooter).Self.Bugged || w.See(target).Self.Bugged {
		t.Fatal("it is on the wrong screen")
	}
	w.hurt(bug, 1, Blame{Player: target})
	run(w, 3)
	if w.See(shooter).Self.Bugged {
		t.Fatal("still bugged")
	}
	if w.healthOf(shooter) != rules.MaxHealth {
		t.Fatal("bugs do not bite")
	}
}

func TestRootCannotBeHurtNorHide(t *testing.T) {
	t.Parallel()
	w := newDuel(1500)
	w.dropItem(w.at(target), Item{Kind: SudoItem})
	run(w, 2)
	if w.player.Get(w.seat(target).entity).root != 0 {
		t.Fatal("nobody asked for it")
	}
	w.Apply(target, Input{Use: true}, 0)
	w.Step()
	w.hurt(w.seat(target).entity, 1000, Blame{Player: shooter})
	if w.healthOf(target) != rules.MaxHealth {
		t.Fatal("root was hurt")
	}
	if v := w.See(shooter); len(v.Beacons) != 1 || len(v.Players) != 0 {
		t.Fatalf("beacons %v, players %v", v.Beacons, v.Players)
	}
	if got := w.TakeWarnings(); !slices.Equal(got, []Warning{{Sudo, target}}) {
		t.Fatalf("reported %v", got)
	}
	run(w, rootTicks)
	w.hurt(w.seat(target).entity, 1000, Blame{Player: shooter})
	if w.healthOf(target) != 0 {
		t.Fatal("root forever")
	}
}

func TestASignIsReadByStandingStill(t *testing.T) {
	t.Parallel()
	w := newDuel(1000)
	w.newSign(w.at(shooter))
	w.flush()
	read := func(ticks int) {
		for range ticks {
			w.act(shooter, rules.Input{})
			w.Step()
		}
	}
	read(readTicks - 5)
	if w.See(shooter).Signs[0].Read < 0.9 {
		t.Fatal("not read")
	}
	w.act(shooter, rules.Input{MoveY: 1}) // looks up
	w.Step()
	w.act(shooter, rules.Input{})
	w.Step()
	w.act(shooter, rules.Input{})
	run(w, 3)
	if w.See(shooter).Signs[0].Read > 0.1 {
		t.Fatal("did not lose the line")
	}
	read(readTicks + 1)
	if !w.See(shooter).Signs[0].Closed {
		t.Fatal("still open")
	}
}
