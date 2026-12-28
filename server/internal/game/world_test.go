package game

import (
	"math"
	"testing"

	"github.com/gunsurvival/gunsurvival/server/internal/rules"
)

const (
	shooter PlayerID = 1
	target  PlayerID = 2
)

// newDuel puts two players without protection on an empty map, the target distance to
// the right of the shooter.
func newDuel(distance float64) *World {
	w := NewWorld(0)
	w.AddPlayer(shooter)
	w.AddPlayer(target)
	for range protectTicks {
		w.Step()
	}
	w.place(target, w.players[0].X+distance, w.players[0].Y)
	return w
}

func (w *World) place(id PlayerID, x, y float64) {
	i, _ := w.find(id)
	w.players[i].X, w.players[i].Y = x, y
	for tick := range uint32(maxBehind + 1) {
		w.players[i].remember(tick)
	}
}

func run(w *World, ticks int) {
	for range ticks {
		w.Step()
	}
}

func TestFourHitsKillAndTheDeadComeBack(t *testing.T) {
	t.Parallel()
	w := newDuel(300)
	victim := w.players[1]
	for hit := 1; hit <= 4; hit++ {
		w.Apply(shooter, rules.Input{Shoot: true}, 0)
		for range rules.Revolver.Cooldown {
			w.Step()
			w.Apply(shooter, rules.Input{}, 0)
		}
		if want := rules.MaxHealth - hit*rules.Revolver.Damage; victim.Health != want {
			t.Fatalf("health %d after %d hits, want %d", victim.Health, hit, want)
		}
	}
	run(w, respawnTicks)
	if victim.Health != rules.MaxHealth || !victim.Protected {
		t.Fatalf("not back: %+v", victim.Player)
	}
	if w.players[0].Health != rules.MaxHealth {
		t.Fatal("the shooter was hurt")
	}
}

func TestProtectionStopsBulletsUntilItEnds(t *testing.T) {
	t.Parallel()
	w := newDuel(200)
	victim := w.players[1]
	victim.Protected, victim.timer = true, protectTicks
	w.Apply(shooter, rules.Input{Shoot: true}, 0)
	run(w, 10)
	if victim.Health != rules.MaxHealth || len(w.bullets) != 1 || w.bullets[0].Ended == 0 {
		t.Fatalf("health %d, bullets %+v", victim.Health, w.bullets)
	}
	run(w, protectTicks)
	if victim.Protected || len(w.bullets) != 0 {
		t.Fatal("still protected, or the bullet is still listed")
	}
}

// The target walks across the line of fire. The shooter aims at where they see it.
func TestShotsHitWhatTheShooterSaw(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		behind, seen int
		hit          bool
	}{
		{behind: 0, seen: 0, hit: true},
		{behind: 9, seen: 9, hit: true},
		{behind: 0, seen: 20, hit: false},         // without compensation
		{behind: 1_000_000, seen: 40, hit: false}, // a lie about it does not help
	} {
		w := newDuel(400)
		start := w.players[0].Y
		victim := w.players[1]
		w.place(target, victim.X, start-300)
		flightTicks := int(math.Round((400 - 2*rules.PlayerRadius) / (rules.Revolver.BulletSpeed / rules.TickRate)))
		// It is on the line, as the shooter sees it, when the bullet gets there.
		const speed = float64(rules.PlayerSpeed) / rules.TickRate
		fireAt := int(300/speed) + c.seen - flightTicks
		for tick := range fireAt + 60 {
			w.Apply(target, rules.Input{MoveY: 1}, 0)
			w.Apply(shooter, rules.Input{Shoot: tick == fireAt}, c.behind)
			w.Step()
		}
		if hit := victim.Health < rules.MaxHealth; hit != c.hit {
			t.Errorf("behind %d, seen %d ticks late: hit is %v", c.behind, c.seen, hit)
		}
	}
}

func TestRocksStopPlayersFromBeingHit(t *testing.T) {
	t.Parallel()
	w := newDuel(600)
	from := w.players[0]
	w.Map.Rocks = []rules.Rock{{X: from.X + 300, Y: from.Y, Radius: 80}}
	w.Apply(shooter, rules.Input{Shoot: true}, 0)
	run(w, rules.MaxLife)
	if w.players[1].Health != rules.MaxHealth || from.Health != rules.MaxHealth {
		t.Fatal("somebody was hit through a rock, or by their own bullet")
	}
}

func TestSpawnsAreFreeAndApart(t *testing.T) {
	t.Parallel()
	w := NewWorld(3)
	for id := range PlayerID(20) {
		w.AddPlayer(id + 1)
	}
	for i, p := range w.players {
		if !w.Map.Free(p.X, p.Y, rules.PlayerRadius) {
			t.Fatalf("player %d is in a rock", p.ID)
		}
		for _, other := range w.players[i+1:] {
			if math.Hypot(p.X-other.X, p.Y-other.Y) < 4*rules.PlayerRadius {
				t.Fatalf("players %d and %d are too close", p.ID, other.ID)
			}
		}
	}
}

func TestNonFiniteInputIsIgnored(t *testing.T) {
	t.Parallel()
	w := newDuel(300)
	before := w.players[0].Player
	for _, in := range []rules.Input{{MoveX: math.NaN()}, {MoveY: math.Inf(1)}, {Aim: math.NaN()}} {
		w.Apply(shooter, in, 0)
	}
	if w.players[0].Player != before {
		t.Fatalf("player changed: %+v", w.players[0])
	}
}
