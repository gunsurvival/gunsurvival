package rules

import (
	"cmp"
	"encoding/json"
	"flag"
	"math"
	"os"
	"testing"
)

var update = flag.Bool("update", false, "rewrite testdata")

const (
	fixtureFile = "testdata/rules.json"
	fixtureSeed = 7
)

type inputJSON struct {
	Ticks  int     `json:"ticks"`
	MoveX  float64 `json:"move_x"`
	MoveY  float64 `json:"move_y"`
	Aim    float64 `json:"aim"`
	Shoot  bool    `json:"shoot"`
	Reload bool    `json:"reload"`
	Swap   bool    `json:"swap"`
	Pace   int     `json:"pace"` // in percent, 0 for 100
	Push   float64 `json:"push"` // sideways, when it begins
	Frozen bool    `json:"frozen"`
}

type fixture struct {
	Seed  uint32       `json:"seed"`
	Rocks [][3]float64 `json:"rocks"`
	// Crates stand there during Play.
	Crates [][2]float64 `json:"crates"`
	Start  [2]float64   `json:"start"`
	// Sessions are played without and with laws.
	Sessions []session `json:"sessions"`
}

type session struct {
	Tuning []float64 `json:"tuning"`
	// Play is one player's; after each part they are as in Players.
	Play    []inputJSON `json:"play"`
	Players [][]float64 `json:"players"` // the numbers of cmd/rules
	Angles  []float64   `json:"angles"`  // of every bullet
	Flights []flight    `json:"flights"`
}

type flight struct {
	X     float64      `json:"x"`
	Y     float64      `json:"y"`
	Angle float64      `json:"angle"`
	Gun   GunKind      `json:"gun"`
	Path  [][3]float64 `json:"path"` // x, y, bounced
}

func TestReturningBulletsEndWhereTheyBegan(t *testing.T) {
	t.Parallel()
	m := &Map{Size: 5000}
	b := NewBullet(Place{2000, 2000}, 0.3, &GunStats{BulletSpeed: 900, Life: 80, Returns: true})
	start, farthest := b.Place, 0.0
	for b.Step(m) {
		farthest = max(farthest, start.Distance(b.Place))
	}
	if d := start.Distance(b.Place); d > 1e-6 || farthest < 400 || farthest > 600 {
		t.Errorf("ended %v away, after %v", d, farthest)
	}
}

// The client's rules.test.ts replays the same file with its WebAssembly copy of this
// package. After a change here run make rules and then make fixtures.
func TestRulesMatchFixture(t *testing.T) {
	t.Parallel()
	m := NewMap(fixtureSeed)
	rock := m.Rocks[0]
	got := fixture{Seed: fixtureSeed, Start: [2]float64{rock.X - rock.Radius - 100, rock.Y + 5}}
	for _, r := range m.Rocks {
		got.Rocks = append(got.Rocks, [3]float64{r.X, r.Y, r.Radius})
	}
	m.Crates = []Place{{got.Start[0] - 30, got.Start[1] + 300}, {got.Start[0] + 200, got.Start[1] + 400}}
	for _, c := range m.Crates {
		got.Crates = append(got.Crates, [2]float64{c.X, c.Y})
	}
	normal, odd := NewTuning(), NewTuning()
	odd.PlayerSpeed, odd.Slip, odd.WindX, odd.WindY, odd.Steer = 420, 0.93, 30, -12, 2
	gun := &odd.Guns[Revolver]
	gun.Curve, gun.Turn, gun.Recoil, gun.Bounces, gun.Edges, gun.Life = 0.03, math.Pi, 900, 4, true, MaxLife
	odd.Guns[AWP].Ghost, odd.Guns[AK47].Returns = true, true
	odd.Guns[FirstNewGun] = *gun
	for _, tuning := range []Tuning{normal, odd} {
		got.Sessions = append(got.Sessions, play(m, &tuning, Place{got.Start[0], got.Start[1]}))
	}

	data, err := json.MarshalIndent(got, "", " ")
	if err != nil {
		t.Fatal(err)
	}
	if *update {
		if err = os.WriteFile(fixtureFile, append(data, '\n'), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(fixtureFile)
	if err != nil {
		t.Fatal(err)
	}
	// Other processors round the last digit differently, so compare numbers, not text.
	if !sameNumbers(t, data, want) {
		t.Fatal("the rules changed: if that is intended, run make rules fixtures")
	}
}

func play(m *Map, tuning *Tuning, at Place) session {
	rock := m.Rocks[0]
	got := session{
		Tuning: tuning.Numbers(),
		Play: []inputJSON{
			{Ticks: 90, MoveX: 1, Aim: 0.5},                            // into the rock and around it
			{Ticks: 200, MoveX: -0.3, MoveY: 30, Aim: -2, Shoot: true}, // empties the revolver and reloads
			{Ticks: 1, Swap: true},
			{Ticks: 120, Aim: 1, Shoot: true}, // the shotgun, slower and in a cone
			{Ticks: 1, Reload: true, Push: 1500},
			{Ticks: 400, MoveX: 1, Shoot: true}, // until there is no spare ammo either
			{Ticks: 30, MoveX: 1, Aim: 2, Shoot: true, Frozen: true},
			{Ticks: 1500, MoveX: -1, MoveY: -1, Pace: 122}, // into the corner, on coffee
		},
	}
	h := NewHands()
	h.Protected = true
	h.Slots[1] = Held{Gun: Shotgun, Loaded: 2, Spare: 4}
	for _, in := range got.Play {
		h.Pace, h.Frozen = cmp.Or(in.Pace, 100), in.Frozen
		h.Push(in.Push, 0)
		for range in.Ticks {
			fired := Step(&at, &h, Input{MoveX: in.MoveX, MoveY: in.MoveY, Aim: in.Aim, Shoot: in.Shoot, Reload: in.Reload, Swap: in.Swap}, m, tuning)
			for i := range fired {
				got.Angles = append(got.Angles, h.PelletAngle(i, tuning))
			}
		}
		got.Players = append(got.Players, numbers(at, &h))
	}
	for _, f := range []flight{
		{X: rock.X - 400, Y: rock.Y + 20, Angle: 0, Gun: Revolver},                   // bounces
		{X: rock.X - 400, Y: rock.Y + 20, Angle: 0, Gun: Bazooka},                    // does not
		{X: rock.X, Y: rock.Y - rock.Radius - 40, Angle: math.Pi / 2, Gun: Revolver}, // starts at a rock
		{X: 60, Y: 60, Angle: -2.5, Gun: AWP},                                        // leaves the map
		{X: 1500, Y: 1500, Angle: 1, Gun: AWP},
		{X: 100, Y: 100, Angle: -2.5, Gun: FirstNewGun}, // off the edge, if there is such a gun
	} {
		b := NewBullet(Place{f.X, f.Y}, f.Angle, tuning.Gun(f.Gun))
		f.Path = [][3]float64{{b.X, b.Y, 0}}
		for flying := true; flying; {
			flying = b.Step(m)
			f.Path = append(f.Path, [3]float64{b.X, b.Y, number(b.Bounced)})
		}
		got.Flights = append(got.Flights, f)
	}
	return got
}

func sameNumbers(t *testing.T, a, b []byte) bool {
	t.Helper()
	var x, y any
	if err := json.Unmarshal(a, &x); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, &y); err != nil {
		t.Fatal(err)
	}
	return same(x, y)
}

func same(x, y any) bool {
	switch x := x.(type) {
	case float64:
		y, ok := y.(float64)
		return ok && math.Abs(x-y) < 1e-6
	case []any:
		y, ok := y.([]any)
		if !ok || len(x) != len(y) {
			return false
		}
		for i := range x {
			if !same(x[i], y[i]) {
				return false
			}
		}
		return true
	case map[string]any:
		y, ok := y.(map[string]any)
		if !ok || len(x) != len(y) {
			return false
		}
		for k := range x {
			if !same(x[k], y[k]) {
				return false
			}
		}
		return true
	default:
		return x == y
	}
}

func number(b bool) float64 {
	if b {
		return 1
	}
	return 0
}

func numbers(at Place, h *Hands) []float64 {
	n := append(make([]float64, 0, 22), at.X, at.Y, h.Aim, float64(h.Slot), float64(h.Wait), number(h.Reloading), float64(h.Shots), number(h.Protected), number(h.Boxed))
	for _, held := range h.Slots {
		n = append(n, float64(held.Gun), float64(held.Loaded), float64(held.Spare))
	}
	return append(n, float64(h.Pace), float64(h.Size), number(h.Frozen), h.PushX, h.PushY, h.SlideX, h.SlideY)
}

func TestNobodyEntersARock(t *testing.T) {
	t.Parallel()
	m := NewMap(fixtureSeed)
	at, h := Place{PlayerRadius, PlayerRadius}, NewHands()
	angle, tuning := 0.7, NewTuning()
	tuning.Slip = 0.9
	for tick := range 60 * TickRate {
		if tick%200 == 0 {
			angle += 2.4
		}
		Step(&at, &h, Input{MoveX: math.Cos(angle), MoveY: math.Sin(angle)}, m, &tuning)
		if !m.Free(at, PlayerRadius-1e-6) {
			t.Fatalf("inside a rock at %v", at)
		}
		if at.X < PlayerRadius || at.Y < PlayerRadius || at.X > m.Size-PlayerRadius || at.Y > m.Size-PlayerRadius {
			t.Fatalf("outside the map at %v", at)
		}
	}
}

func TestDiagonalIsNotFaster(t *testing.T) {
	t.Parallel()
	at, h, tuning := Place{1000, 1000}, NewHands(), NewTuning()
	for range TickRate {
		Step(&at, &h, Input{MoveX: 50, MoveY: 50}, NewMap(0), &tuning)
	}
	if d := at.Distance(Place{1000, 1000}); math.Abs(d-PlayerSpeed) > 1e-6 {
		t.Fatalf("moved %v in one second, want %v", d, PlayerSpeed)
	}
}

func TestShootingThrowsOffTheCrateFirst(t *testing.T) {
	t.Parallel()
	at, h, m, tuning := Place{1000, 1000}, NewHands(), NewMap(0), NewTuning()
	h.Boxed = true
	if fired := Step(&at, &h, Input{Shoot: true}, m, &tuning); fired != 0 || h.Boxed {
		t.Fatalf("fired %d, boxed %v", fired, h.Boxed)
	}
	for tick := range unboxTicks {
		if fired := Step(&at, &h, Input{Shoot: true}, m, &tuning); (fired > 0) != (tick == unboxTicks-1) {
			t.Fatalf("fired %d in tick %d", fired, tick)
		}
	}
}

func TestEveryGunIsWithinLimits(t *testing.T) {
	t.Parallel()
	tuning := NewTuning()
	for gun := Revolver; gun < gunKinds; gun++ {
		if s := tuning.Gun(gun); s.Life > MaxLife || s.Pellets > MaxPellets || s.Pellets == 0 || s.Pace == 0 || s.Magazine > 255 || s.Reload > 255 {
			t.Errorf("gun %d: %+v", gun, s)
		}
	}
	for _, unknown := range []GunKind{99, -1, FirstNewGun} {
		if tuning.Gun(unknown) != tuning.Gun(NoGun) {
			t.Error("an unknown gun is not harmless")
		}
	}
	if n := len(tuning.Numbers()); n > 1024 {
		t.Errorf("%d numbers do not fit into the client's buffer", n)
	}
}

func TestEveryMapHasRoom(t *testing.T) {
	t.Parallel()
	for seed := range uint32(200) {
		m := NewMap(seed + 1)
		solid := append(m.Rocks, m.Spots...) //nolint:gocritic // both are thrown away
		for i, a := range solid {
			for _, b := range solid[i+1:] {
				if gap := a.Distance(b.Place) - a.Radius - b.Radius; gap < 2*PlayerRadius {
					t.Fatalf("seed %d: only %v between two solid things", seed+1, gap)
				}
			}
		}
	}
}

func TestASwordNeverGetsEmpty(t *testing.T) {
	t.Parallel()
	tuning, m := NewTuning(), NewMap(1)
	tuning.Guns[Revolver].Magazine = Uncounted
	h := NewHands()
	place, before := Place{}, h.Held().Loaded
	shots := 0
	for range 600 {
		shots += Step(&place, &h, Input{Shoot: true}, m, &tuning)
	}
	if h.Held().Loaded != before || shots < 25 {
		t.Fatalf("%d shots, %d rounds left of %d", shots, h.Held().Loaded, before)
	}
}
