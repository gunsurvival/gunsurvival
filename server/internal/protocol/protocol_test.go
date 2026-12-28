package protocol

import (
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"os"
	"reflect"
	"testing"

	"github.com/gunsurvival/gunsurvival/server/internal/game"
)

var update = flag.Bool("update", false, "rewrite testdata")

const snapshotsFile = "testdata/snapshots.json"

type snapshotCase struct {
	Name string `json:"name"`
	// Ack is what the client has, as the server knows it.
	Ack      uint32        `json:"ack"`
	Tick     uint32        `json:"tick"`
	InputSeq uint32        `json:"input_seq"`
	Players  []PlayerState `json:"players"`
	Bytes    []byte        `json:"bytes"`
}

// The client's wire.test.ts decodes the same file, in order. After changing the format on
// purpose, run make fixtures and change client/src/net/wire.ts to match.
func TestSnapshotsMatchFixture(t *testing.T) {
	t.Parallel()
	one := PlayerState{ID: 1, InputSeq: 40, X: 16000, Y: 16000, Aim: 0}
	two := PlayerState{ID: 2, InputSeq: 9, X: 640, Y: 31360, Aim: 4095}
	three := PlayerState{ID: 300, X: 65535, Y: 0, Aim: 7}
	at := func(p PlayerState, dx, dy int, aim uint32) PlayerState {
		p.X, p.Y, p.Aim = uint32(int(p.X)+dx), uint32(int(p.Y)+dy), aim
		return p
	}
	got := []snapshotCase{
		{Name: "first, nothing to build on", Tick: 1000, Players: []PlayerState{one, two}},
		{Name: "nothing changed", Ack: 1000, Tick: 1002, Players: []PlayerState{one, two}},
		{Name: "a small step and a turn", Ack: 1000, Tick: 1004, Players: []PlayerState{at(one, -160, 160, 0), at(two, 0, 0, 5)}},
		{Name: "several steps", Ack: 1002, Tick: 1006, Players: []PlayerState{at(one, -2048, 2047, 9), at(two, 256, 0, 5)}},
		{Name: "a teleport and a new player", Ack: 1006, Tick: 1008, Players: []PlayerState{at(one, 9000, -9000, 9), two, three}},
		{Name: "a player left", Ack: 1008, Tick: 1010, Players: []PlayerState{one, three}},
		{Name: "the acknowledged one is unknown", Ack: 7, Tick: 1012, Players: []PlayerState{one}},
		{Name: "nobody", Ack: 1012, Tick: 1014, Players: []PlayerState{}},
	}
	e := NewSnapshotEncoder(1)
	for i := range got {
		c := &got[i]
		s := &State{Tick: c.Tick, Players: c.Players}
		c.InputSeq = e.ownInputSeq(s)
		c.Bytes = e.Encode(s, c.Ack)
	}
	if *update {
		data, err := json.MarshalIndent(got, "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(snapshotsFile, append(data, '\n'), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	data, err := os.ReadFile(snapshotsFile)
	if err != nil {
		t.Fatal(err)
	}
	var want []snapshotCase
	if err := json.Unmarshal(data, &want); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatal("the format changed; if that is intended, run make fixtures")
	}
}

// inputsFile is written by the client's tests (make fixtures).
const inputsFile = "testdata/inputs.json"

func TestDecodesInputsFromClient(t *testing.T) {
	t.Parallel()
	data, err := os.ReadFile(inputsFile)
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Name   string       `json:"name"`
		Ack    uint32       `json:"ack"`
		Inputs []game.Input `json:"inputs"`
		Bytes  []byte       `json:"bytes"`
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	for _, c := range cases {
		got, err := DecodeInputs(c.Bytes)
		if err != nil {
			t.Fatalf("%s: %v", c.Name, err)
		}
		// Exactly equal, not nearly: the client predicts with these very numbers.
		if got.Ack != c.Ack || !reflect.DeepEqual(got.Inputs, c.Inputs) {
			t.Errorf("%s: got %+v, want %+v", c.Name, got, c)
		}
	}
}

func FuzzDecodeInputs(f *testing.F) {
	f.Add([]byte{})
	f.Add([]byte{0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff})
	f.Fuzz(func(t *testing.T, data []byte) {
		packet, err := DecodeInputs(data)
		if err != nil {
			return
		}
		for _, in := range packet.Inputs {
			if math.Abs(in.MoveX) > 1.01 || math.Abs(in.MoveY) > 1.01 || in.Aim < 0 || in.Aim > 2*math.Pi {
				t.Fatalf("out of range: %+v", in)
			}
		}
	})
}

// Reports the size and cost of one snapshot for one client whose last
// acknowledgement is four snapshots old, about 130 ms.
func BenchmarkSnapshot(b *testing.B) {
	for _, players := range []int{10, 50, 100, 200} {
		b.Run(fmt.Sprintf("players=%d", players), func(b *testing.B) {
			w := game.NewWorld()
			for range players {
				w.AddPlayer()
			}
			e := NewSnapshotEncoder(1)
			var bytes, first int
			seq := uint32(0)
			for b.Loop() {
				for range 2 {
					seq++
					for id := range players {
						angle := float64(id) + float64(seq)/60
						w.QueueInput(game.PlayerID(id+1), game.Input{
							Seq: seq, MoveX: math.Cos(angle), MoveY: math.Sin(angle), Aim: float64(seq/6*uint32(id%3)) / 9,
						})
					}
					w.Step()
				}
				data := e.Encode(Capture(w), w.Tick()-min(w.Tick(), 8))
				if first == 0 {
					first = len(data)
				}
				bytes += len(data)
			}
			b.ReportMetric(float64(bytes)/float64(b.N), "bytes/snapshot")
			b.ReportMetric(float64(first), "bytes/first")
		})
	}
}
