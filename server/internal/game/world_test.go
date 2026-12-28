package game

import (
	"encoding/json"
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
	for _, id := range []PlayerID{shooter, target} {
		w.Join(id)
		w.Play(id, "somebody")
	}
	run(w, protectTicks)
	at := *w.place.Get(w.seats[0].entity)
	w.put(target, rules.Place{X: at.X + distance, Y: at.Y})
	return w
}

func (w *World) put(id PlayerID, at rules.Place) { w.moveTo(w.seat(id).entity, at) }

func (w *World) at(id PlayerID) rules.Place { return *w.place.Get(w.seat(id).entity) }
func (w *World) healthOf(id PlayerID) int   { return w.health.Get(w.seat(id).entity).Now }
func (w *World) handsOf(id PlayerID) *rules.Hands {
	return w.hands.Get(w.seat(id).entity)
}

func (w *World) act(id PlayerID, in rules.Input) { w.Apply(id, Input{Input: in}, 0) }

func run(w *World, ticks int) {
	for range ticks {
		w.Step()
	}
}

func TestFourHitsKillAndTheDeadComeBack(t *testing.T) {
	t.Parallel()
	w := newDuel(300)
	for hit := 1; hit <= 4; hit++ {
		w.act(shooter, rules.Input{Shoot: true})
		for range w.gun(rules.Revolver).Cooldown {
			w.Step()
			w.act(shooter, rules.Input{})
		}
		if want := rules.MaxHealth - 25*hit; w.healthOf(target) != want {
			t.Fatalf("health %d after %d hits, want %d", w.healthOf(target), hit, want)
		}
	}
	news, _ := w.TakeNews()
	if len(news) != 1 || news[0].Victim != target || news[0].By != (Blame{Player: shooter, Gun: rules.Revolver}) {
		t.Fatalf("news %+v", news)
	}
	if v := w.See(shooter); len(v.Graves) != 1 || len(v.Players) != 0 {
		t.Fatalf("%d graves, %d players", len(v.Graves), len(v.Players))
	}
	run(w, respawnTicks)
	if w.healthOf(target) != rules.MaxHealth || !w.handsOf(target).Protected {
		t.Fatal("not back")
	}
	if w.healthOf(shooter) != rules.MaxHealth || w.seat(shooter).Kills != 1 {
		t.Fatal("the shooter was hurt, or got no credit")
	}
}

func TestProtectionStopsBulletsUntilItEnds(t *testing.T) {
	t.Parallel()
	w := newDuel(200)
	w.handsOf(target).Protected = true
	w.player.Get(w.seat(target).entity).timer = protectTicks
	w.act(shooter, rules.Input{Shoot: true})
	run(w, 10)
	if v := w.See(shooter); w.healthOf(target) != rules.MaxHealth || len(v.Bullets) != 1 || v.Bullets[0].Ended == 0 {
		t.Fatalf("health %d, bullets %+v", w.healthOf(target), v.Bullets)
	}
	run(w, protectTicks)
	if w.handsOf(target).Protected || len(w.See(shooter).Bullets) != 0 {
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
		start := w.at(shooter)
		w.put(target, rules.Place{X: start.X + 400, Y: start.Y - 300})
		stats := w.gun(rules.Revolver)
		flight := int(math.Round((400 - 2*rules.PlayerRadius) / (stats.BulletSpeed / rules.TickRate)))
		// It is on the line, as the shooter sees it, when the bullet gets there.
		const speed = float64(rules.PlayerSpeed) / rules.TickRate
		fireAt := int(300/speed) + c.seen - flight
		for tick := range fireAt + 60 {
			w.act(target, rules.Input{MoveY: 1})
			w.Apply(shooter, Input{Shoot: tick == fireAt}, c.behind)
			w.Step()
		}
		if hit := w.healthOf(target) < rules.MaxHealth; hit != c.hit {
			t.Errorf("behind %d, seen %d ticks late: hit is %v", c.behind, c.seen, hit)
		}
	}
}

func TestARockSendsTheBulletBack(t *testing.T) {
	t.Parallel()
	w := newDuel(600)
	from := w.at(shooter)
	w.Map.Rocks = []rules.Circle{{X: from.X + 300, Y: from.Y, Radius: 80}}
	for w.healthOf(shooter) > 0 {
		w.act(shooter, rules.Input{Shoot: true})
		w.Step()
		if w.tick > 5000 {
			t.Fatal("nobody can shoot themselves")
		}
	}
	if w.healthOf(target) != rules.MaxHealth {
		t.Fatal("somebody was hit through a rock")
	}
	news, _ := w.TakeNews()
	if len(news) != 1 || news[0].By.Cause != ByRicochet || news[0].By.Player != shooter || w.seat(shooter).Kills != 0 {
		t.Fatalf("news %+v, kills %d", news, w.seat(shooter).Kills)
	}
}

func TestAStillPlayerInABushIsNotSent(t *testing.T) {
	t.Parallel()
	w := newDuel(500)
	w.Map.Bushes = []rules.Circle{{Place: w.at(target), Radius: 80}}
	seen := func() bool { return len(w.See(shooter).Players) == 1 }
	if !seen() {
		t.Fatal("hidden at once")
	}
	wait := func() {
		for range max(stillTicks, shotNoise) {
			w.act(target, rules.Input{})
			w.Step()
		}
	}
	wait()
	if seen() || !w.See(target).Self.Hidden {
		t.Fatal("not hidden")
	}
	w.act(target, rules.Input{Shoot: true, Aim: 1})
	if !seen() {
		t.Fatal("hidden while shooting")
	}
	wait()
	w.act(target, rules.Input{MoveX: 0.1})
	if !seen() {
		t.Fatal("hidden while walking")
	}
	wait()
	w.player.Get(w.seat(target).entity).painted = 10
	if !seen() {
		t.Fatal("hidden in bright paint")
	}
	wait()
	w.put(shooter, rules.Place{X: w.at(target).X - sniffDistance + 1, Y: w.at(target).Y})
	if !seen() {
		t.Fatal("hidden from somebody who stands next to them")
	}
}

func TestAPlayerInACrateLooksLikeOne(t *testing.T) {
	t.Parallel()
	w := newDuel(300)
	w.dropItem(w.at(target), Item{Kind: BoxItem})
	w.flush()
	w.Apply(target, Input{Use: true}, 0)
	w.Step()
	if v := w.See(shooter); !w.handsOf(target).Boxed || len(v.Players) != 1 {
		t.Fatal("no crate on, or already disguised")
	}
	for range stillTicks {
		w.act(target, rules.Input{})
		w.Step()
	}
	v := w.See(shooter)
	if len(v.Players) != 0 || len(v.Crates) != 1 || v.Crates[0].Place != w.at(target) {
		t.Fatalf("players %+v, crates %+v", v.Players, v.Crates)
	}
	if len(w.Map.Crates) != 1 {
		t.Fatal("others can walk through it")
	}
	// The first bullet only breaks the crate.
	w.act(shooter, rules.Input{Shoot: true})
	run(w, 20)
	if w.handsOf(target).Boxed || w.healthOf(target) != rules.MaxHealth || len(w.See(shooter).Players) != 1 {
		t.Fatal("the crate did not take the bullet")
	}
}

func TestDeathDropsGunsIntoAGrave(t *testing.T) {
	t.Parallel()
	w := newDuel(300)
	w.handsOf(target).Slots[1] = rules.Held{Gun: rules.AWP, Loaded: 2, Spare: 3}
	at := w.at(target)
	w.hurt(w.seat(target).entity, 1000, Blame{Player: shooter})
	w.Step()
	w.Step()
	if guns := w.handsOf(target).Slots; len(w.See(shooter).Graves) != 1 {
		t.Fatalf("no grave; hands %+v", guns)
	}
	for q := w.graves.Query(); q.Next(); {
		w.later(func() {})
		e := q.Entity()
		w.later(func() { w.hurt(e, 1000, Blame{}) })
	}
	w.flush()
	w.put(shooter, at)
	var gun *SeenItem
	for _, item := range w.See(shooter).Items {
		if item.Kind == GunItem {
			gun = &item
		}
	}
	if gun == nil || gun.Held.Gun != rules.AWP {
		t.Fatal("no AWP in the grave")
	}
	w.put(shooter, gun.Place)
	w.Step()
	if held := w.handsOf(shooter).Held(); *held != (rules.Held{Gun: rules.AWP, Loaded: 2, Spare: 3}) {
		t.Fatalf("picked up %+v", held)
	}
	run(w, respawnTicks)
	if hands := w.handsOf(target); hands.Slots[1].Gun != rules.NoGun || hands.Slots[0].Gun != rules.Revolver {
		t.Fatalf("came back with %+v", hands.Slots)
	}
}

func TestBlastHurtsEveryoneAlsoWhoFired(t *testing.T) {
	t.Parallel()
	w := newDuel(110)
	w.handsOf(shooter).Slots[0] = rules.Held{Gun: rules.Bazooka, Loaded: 1}
	w.act(shooter, rules.Input{Shoot: true})
	run(w, 10)
	if w.healthOf(target) >= 40 || w.healthOf(shooter) >= rules.MaxHealth || w.healthOf(shooter) == 0 {
		t.Fatalf("health: target %d, shooter %d", w.healthOf(target), w.healthOf(shooter))
	}
}

func TestTheCrownGoesToTheLongestStreak(t *testing.T) {
	t.Parallel()
	w := newDuel(300)
	for range crownStreak {
		w.hurt(w.seat(target).entity, 1000, Blame{Player: shooter})
		run(w, respawnTicks+protectTicks+1)
	}
	if w.Leader() != shooter || !w.See(target).Players[0].Crowned {
		t.Fatal("no crown")
	}
	w.TakeNews()
	w.hurt(w.seat(shooter).entity, 1000, Blame{Cause: ByDaemon})
	w.Step()
	if news, _ := w.TakeNews(); w.Leader() != 0 || !news[0].Dethroned {
		t.Fatalf("still crowned; news %+v", news)
	}
}

func TestDaemonsHuntAndBite(t *testing.T) {
	t.Parallel()
	w := newDuel(1500)
	at := w.at(target)
	w.newBeast(Daemon, rules.Place{X: at.X, Y: at.Y + 400})
	w.flush()
	run(w, 4*rules.TickRate)
	if w.healthOf(target) >= rules.MaxHealth || w.healthOf(shooter) != rules.MaxHealth {
		t.Fatalf("health: near %d, far %d", w.healthOf(target), w.healthOf(shooter))
	}
}

// Many players do random things for a while. Nothing may break, and nobody may end up
// inside a rock.
func TestAWildCrowd(t *testing.T) {
	t.Parallel()
	w := NewWorld(11)
	for id := range PlayerID(16) {
		w.Join(id + 1)
		w.Play(id+1, "somebody")
	}
	inputs := make([]Input, 17)
	kinds := map[What]bool{}
	for tick := range 120 * rules.TickRate {
		for id := PlayerID(1); id <= 16; id++ {
			if w.chance(0.03) {
				angle := w.rng.Float64() * 7
				inputs[id] = Input{
					MoveX: math.Cos(angle), MoveY: math.Sin(angle), Aim: w.rng.Float64() * 7, Shoot: w.chance(0.7), Swap: w.chance(0.2),
					Use: w.chance(0.5), Taunt: w.chance(0.1), Power: w.chance(0.3),
				}
			}
			w.Apply(id, inputs[id], int(id))
		}
		w.Step()
		if tick%300 == 0 {
			for id := PlayerID(1); id <= 16; id++ {
				gun := rules.GunKind(1 + w.rng.IntN(int(rules.PaintGun)))
				w.handsOf(id).Slots[1] = rules.Held{Gun: gun, Loaded: 1, Spare: 20}
				w.install(w.seat(id).entity, Runtime(1+w.rng.IntN(int(PHP))), w.at(id))
			}
			w.start(1 + Mischief(tick/300)%(mischiefs-1))
			w.Leave(3)
			w.Join(3)
			w.Play(3, "again")
		}
		for q := w.happenings.Query(); q.Next(); {
			_, _, h := q.Get()
			kinds[h.What] = true
		}
		for _, s := range w.seats {
			if at := *w.place.Get(s.entity); !(&rules.Map{Rocks: w.Map.Rocks}).Free(at, rules.PlayerRadius-20) {
				t.Fatalf("player %d is in a rock at %v", s.ID, at)
			}
		}
	}
	for _, what := range []What{Explosion, Rustle, Taunt, CrateHit, CrateBroke, Pickup, Bite, Splat, Honk, Death, Squeal, Incoming, Poof, Reborn, Borrowed} {
		if !kinds[what] {
			t.Errorf("happening %d never happened", what)
		}
	}
	news, _ := w.TakeNews()
	t.Logf("%d deaths", len(news))
}

func TestTheSameSeedPlaysTheSame(t *testing.T) {
	t.Parallel()
	play := func() string {
		w := NewWorld(5)
		for id := range PlayerID(4) {
			w.Join(id + 1)
			w.Play(id+1, "somebody")
		}
		for tick := range 1500 {
			for id := range PlayerID(4) {
				w.act(id+1, rules.Input{MoveX: math.Sin(float64(tick/50) + float64(id)), MoveY: 1, Aim: float64(tick), Shoot: true})
			}
			w.Step()
		}
		data, err := json.Marshal([]any{w.See(1), w.See(2), w.See(3), w.See(4)})
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	if first, second := play(), play(); first != second {
		t.Fatal("two worlds with the same seed differ")
	}
}

func TestWatchersSeeButAreNotSeen(t *testing.T) {
	t.Parallel()
	w := newDuel(300)
	w.Join(9)
	v := w.See(9)
	if v.Self != nil || len(v.Players) != 2 {
		t.Fatalf("a watcher sees %+v", v)
	}
	if len(w.See(shooter).Players) != 1 {
		t.Fatal("the watcher is in the world")
	}
}

func TestNonFiniteInputIsIgnored(t *testing.T) {
	t.Parallel()
	w := newDuel(300)
	place, hands := w.at(shooter), *w.handsOf(shooter)
	for _, in := range []rules.Input{{MoveX: math.NaN()}, {MoveY: math.Inf(1)}, {Aim: math.NaN()}} {
		w.act(shooter, in)
	}
	if w.at(shooter) != place || *w.handsOf(shooter) != hands {
		t.Fatal("the player changed")
	}
}

func BenchmarkTick(b *testing.B) {
	w := NewWorld(11)
	const players = 60
	for id := range PlayerID(players) {
		w.Join(id + 1)
		w.Play(id+1, "somebody")
	}
	for b.Loop() {
		for id := range PlayerID(players) {
			w.act(id+1, rules.Input{MoveX: 1, Aim: float64(id), Shoot: true})
		}
		w.Step()
		if w.tick%2 == 0 {
			for id := range PlayerID(players) {
				w.See(id + 1)
			}
		}
	}
}

func TestNobodyComesBackIntoAMouth(t *testing.T) {
	t.Parallel()
	const enough = 300
	for seed := range uint32(20) {
		w := NewWorld(seed)
		w.Join(shooter)
		run(w, 60*rules.TickRate) // for creatures to show up
		w.Play(shooter, "somebody")
		if d := w.toNearestBeast(w.at(shooter)); d < enough {
			t.Errorf("seed %d: a creature is %.0f away", seed, d)
		}
	}
}

func TestAmmoDoesNotPileUp(t *testing.T) {
	t.Parallel()
	w := newDuel(1500)
	at := w.at(target)
	at.X -= 700
	for range 5 {
		w.dropLoot(at, []Item{{Kind: AmmoItem}, {Kind: MedkitItem}})
		w.flush()
	}
	count := map[ItemKind]int{}
	for q := w.items.Query(); q.Next(); {
		_, _, item := q.Get()
		count[item.Kind]++
	}
	if count[AmmoItem] != 1 || count[MedkitItem] != 5 {
		t.Error(count)
	}
}

func TestNothingMovesWhileTheWorldIsHalted(t *testing.T) {
	t.Parallel()
	w := newDuel(300)
	w.act(shooter, rules.Input{Shoot: true})
	run(w, 1)
	w.Halt(60)
	before := w.at(shooter)
	for range 60 {
		w.act(shooter, rules.Input{MoveX: 1, Shoot: true})
		if !w.handsOf(shooter).Frozen {
			t.Fatal("the client would let them move")
		}
		w.Step()
	}
	if w.at(shooter) != before || w.healthOf(target) != rules.MaxHealth {
		t.Error("somebody moved, or was hit")
	}
	w.act(shooter, rules.Input{MoveX: 1})
	if w.at(shooter) == before {
		t.Error("the world did not go on")
	}
}
