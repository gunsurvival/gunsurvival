package game

import (
	"encoding/json"
	"flag"
	"math"
	"os"
	"testing"
)

var update = flag.Bool("update", false, "rewrite testdata")

const movementFile = "testdata/movement.json"

type point struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

type movementCase struct {
	Name  string  `json:"name"`
	Start point   `json:"start"`
	MoveX float64 `json:"move_x"`
	MoveY float64 `json:"move_y"`
	// Path is the position after each tick.
	Path []point `json:"path"`
}

type movementFixture struct {
	TickRate     float64        `json:"tick_rate"`
	WorldWidth   float64        `json:"world_width"`
	WorldHeight  float64        `json:"world_height"`
	PlayerSpeed  float64        `json:"player_speed"`
	PlayerRadius float64        `json:"player_radius"`
	Cases        []movementCase `json:"cases"`
}

// The client's move.test.ts replays the same file. After changing a movement
// rule on purpose, run make fixtures and change client/src/game/move.ts to match.
func TestMovementMatchesFixture(t *testing.T) {
	t.Parallel()
	got := movementFixture{
		TickRate: TickRate, WorldWidth: Width, WorldHeight: Height,
		PlayerSpeed: PlayerSpeed, PlayerRadius: PlayerRadius,
		Cases: []movementCase{
			{Name: "straight", Start: point{X: 1000, Y: 1000}, MoveX: 1},
			{Name: "diagonal", Start: point{X: 1000, Y: 1000}, MoveX: -1, MoveY: 1},
			{Name: "slow", Start: point{X: 1000, Y: 1000}, MoveX: 0.3, MoveY: -0.2},
			{Name: "too long", Start: point{X: 1000, Y: 1000}, MoveX: 30, MoveY: 40},
			{Name: "along the top wall", Start: point{X: 50, Y: 43}, MoveX: -1, MoveY: -1},
			{Name: "into the far corner", Start: point{X: 1955, Y: 1955}, MoveX: 1, MoveY: 1},
			{Name: "standing", Start: point{X: 1000, Y: 1000}},
		},
	}
	for i := range got.Cases {
		c := &got.Cases[i]
		at := c.Start
		for range 5 {
			at.X, at.Y = move(at.X, at.Y, Input{MoveX: c.MoveX, MoveY: c.MoveY})
			c.Path = append(c.Path, at)
		}
	}
	if *update {
		data, err := json.MarshalIndent(got, "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(movementFile, append(data, '\n'), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	data, err := os.ReadFile(movementFile)
	if err != nil {
		t.Fatal(err)
	}
	var want movementFixture
	if err := json.Unmarshal(data, &want); err != nil {
		t.Fatal(err)
	}
	if len(got.Cases) != len(want.Cases) || got.PlayerSpeed != want.PlayerSpeed || got.TickRate != want.TickRate ||
		got.WorldWidth != want.WorldWidth || got.WorldHeight != want.WorldHeight || got.PlayerRadius != want.PlayerRadius {
		t.Fatal("the rules changed: run make fixtures")
	}
	for i, c := range got.Cases {
		for tick, at := range c.Path {
			w := want.Cases[i].Path[tick]
			if math.Hypot(at.X-w.X, at.Y-w.Y) > 1e-9 {
				t.Errorf("%s, tick %d: %v, want %v; if the change is intended, run make fixtures", c.Name, tick+1, at, w)
			}
		}
	}
}
