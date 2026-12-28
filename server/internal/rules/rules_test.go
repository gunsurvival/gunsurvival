package rules

import (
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
}

type fixture struct {
	Seed  uint32       `json:"seed"`
	Rocks [][3]float64 `json:"rocks"`
	Start [2]float64   `json:"start"`
	// Play is one player's session; after each part they are as in Players.
	Play    []inputJSON `json:"play"`
	Players [][]float64 `json:"players"` // x, y, health, ammo, wait, reloading, protected
	Shots   []int       `json:"shots"`   // so far
	Flights []flight    `json:"flights"`
}

type flight struct {
	X     float64      `json:"x"`
	Y     float64      `json:"y"`
	Angle float64      `json:"angle"`
	Path  [][2]float64 `json:"path"`
}

// The client's rules.test.ts replays the same file with its WebAssembly copy of this
// package. After a change here run make rules and then make fixtures.
func TestRulesMatchFixture(t *testing.T) {
	t.Parallel()
	m := NewMap(fixtureSeed)
	rock := m.Rocks[0]
	got := fixture{
		Seed:  fixtureSeed,
		Start: [2]float64{rock.X - rock.Radius - 100, rock.Y + 5},
		Play: []inputJSON{
			{Ticks: 90, MoveX: 1, Aim: 0.5},                            // into the rock and around it
			{Ticks: 200, MoveX: -0.3, MoveY: 30, Aim: -2, Shoot: true}, // empties the gun and reloads
			{Ticks: 1, Reload: true},
			{Ticks: 30, Shoot: true},
			{Ticks: 1500, MoveX: -1, MoveY: -1}, // into the corner
		},
	}
	for _, r := range m.Rocks {
		got.Rocks = append(got.Rocks, [3]float64{r.X, r.Y, r.Radius})
	}
	p := NewPlayer(got.Start[0], got.Start[1])
	p.Protected = true
	shots := 0
	for _, in := range got.Play {
		for range in.Ticks {
			if p.Step(Input{MoveX: in.MoveX, MoveY: in.MoveY, Aim: in.Aim, Shoot: in.Shoot, Reload: in.Reload}, m) {
				shots++
			}
		}
		got.Players = append(got.Players, []float64{
			p.X, p.Y, float64(p.Health), float64(p.Ammo), float64(p.Wait), number(p.Reloading), number(p.Protected),
		})
		got.Shots = append(got.Shots, shots)
	}
	for _, f := range []flight{
		{X: rock.X - 400, Y: rock.Y + 20, Angle: 0},                   // bounces
		{X: rock.X, Y: rock.Y - rock.Radius - 40, Angle: math.Pi / 2}, // starts at a rock
		{X: 60, Y: 60, Angle: -2.5},                                   // leaves the map
		{X: 1500, Y: 1500, Angle: 1},
	} {
		b := NewBullet(f.X, f.Y, f.Angle)
		f.Path = [][2]float64{{b.X, b.Y}}
		for flying := true; flying; {
			flying = b.Step(m)
			f.Path = append(f.Path, [2]float64{b.X, b.Y})
		}
		got.Flights = append(got.Flights, f)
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

func TestNobodyEntersARock(t *testing.T) {
	t.Parallel()
	m := NewMap(fixtureSeed)
	p := NewPlayer(PlayerRadius, PlayerRadius)
	angle := 0.7
	for tick := range 60 * TickRate {
		if tick%200 == 0 {
			angle += 2.4
		}
		p.Step(Input{MoveX: math.Cos(angle), MoveY: math.Sin(angle)}, m)
		if !m.Free(p.X, p.Y, PlayerRadius-1e-6) {
			t.Fatalf("inside a rock at %v, %v", p.X, p.Y)
		}
		if p.X < PlayerRadius || p.Y < PlayerRadius || p.X > m.Size-PlayerRadius || p.Y > m.Size-PlayerRadius {
			t.Fatalf("outside the map at %v, %v", p.X, p.Y)
		}
	}
}

func TestDiagonalIsNotFaster(t *testing.T) {
	t.Parallel()
	m := NewMap(0)
	p := NewPlayer(1000, 1000)
	for range TickRate {
		p.Step(Input{MoveX: 50, MoveY: 50}, m)
	}
	if d := math.Hypot(p.X-1000, p.Y-1000); math.Abs(d-PlayerSpeed) > 1e-6 {
		t.Fatalf("moved %v in one second, want %v", d, PlayerSpeed)
	}
}

func TestDeadPlayersDoNothing(t *testing.T) {
	t.Parallel()
	p := NewPlayer(1000, 1000)
	p.Health = 0
	before := p
	if p.Step(Input{MoveX: 1, Aim: 1, Shoot: true}, NewMap(0)) || p != before {
		t.Fatalf("a dead player acted: %+v", p)
	}
}

func TestEveryMapHasRoom(t *testing.T) {
	t.Parallel()
	for seed := range uint32(200) {
		m := NewMap(seed + 1)
		for i, a := range m.Rocks {
			for _, b := range m.Rocks[i+1:] {
				if gap := math.Hypot(a.X-b.X, a.Y-b.Y) - a.Radius - b.Radius; gap < 2*PlayerRadius {
					t.Fatalf("seed %d: only %v between two rocks", seed+1, gap)
				}
			}
		}
	}
}
