package netcode

import (
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"os"
	"reflect"
	"testing"
)

var update = flag.Bool("update", false, "rewrite testdata")

func testKinds() []Kind {
	return []Kind{
		{Name: "player", Fields: []Field{Range("x", 0, 4000, 1.0/16), Range("y", -100, 4000, 1.0/16), Angle("aim"), Count("health", 100)}},
		{Name: "door", Fields: []Field{Flag("open")}},
	}
}

type fixtureEntity struct {
	Kind   int       `json:"kind"`
	ID     uint32    `json:"id"`
	Values []float64 `json:"values"`
}

type snapshotCase struct {
	Name string `json:"name"`
	// Ack is what the client has, as the server knows it.
	Ack      uint32          `json:"ack"`
	Tick     uint32          `json:"tick"`
	InputSeq uint32          `json:"input_seq"`
	HeardSeq uint32          `json:"heard_seq"`
	Held     uint32          `json:"held"`
	Entities []fixtureEntity `json:"entities"`
	Bytes    []byte          `json:"bytes"`
}

type snapshotFixture struct {
	Kinds []Kind         `json:"kinds"`
	Cases []snapshotCase `json:"cases"`
}

const snapshotsFile = "testdata/snapshots.json"

// The TypeScript tests decode the same file, in order. After changing the format on
// purpose, run make fixtures and change ts/src to match.
func TestSnapshotsMatchFixture(t *testing.T) {
	t.Parallel()
	player := func(id uint32, x, y, aim, health float64) fixtureEntity {
		return fixtureEntity{Kind: 0, ID: id, Values: []float64{x, y, aim, health}}
	}
	door := func(id uint32, open float64) fixtureEntity {
		return fixtureEntity{Kind: 1, ID: id, Values: []float64{open}}
	}
	got := snapshotFixture{Kinds: testKinds(), Cases: []snapshotCase{
		{Name: "first, nothing to build on", Tick: 1000, InputSeq: 40, HeardSeq: 40, Entities: []fixtureEntity{player(1, 1000, 1000, 0, 100), player(2, 40, 1960, 3, 1), door(1, 0)}},
		{Name: "nothing changed", Ack: 1000, Tick: 1002, InputSeq: 42, HeardSeq: 45, Held: 13, Entities: []fixtureEntity{player(1, 1000, 1000, 0, 100), player(2, 40, 1960, 3, 1), door(1, 0)}},
		{Name: "a small step, a turn, a hit, a door", Ack: 1000, Tick: 1004, Entities: []fixtureEntity{player(1, 990, 1010, 0, 75), player(2, 40, 1960, -3, 1), door(1, 1)}},
		{Name: "several steps", Ack: 1002, Tick: 1006, Entities: []fixtureEntity{player(1, 872, 1127.9375, 1, 75), player(2, 56.0625, 1960, 3, 1), door(1, 1)}},
		{Name: "a teleport and newcomers on both sides", Ack: 1006, Tick: 1008, Entities: []fixtureEntity{door(9, 1), player(300, 4000, -100, 0.01, 0), player(2, 40, 1960, 3, 1), player(1, 3000, 0, 1, 75), door(1, 1)}},
		{Name: "one left", Ack: 1008, Tick: 1010, Entities: []fixtureEntity{player(1, 3000, 0, 1, 75), player(300, 4000, -100, 0.01, 0), door(9, 1)}},
		{Name: "an entity with a lower ID appears", Ack: 1010, Tick: 1011, Entities: []fixtureEntity{player(1, 3000, 0, 1, 75), player(7, 5, 5, 5, 5), player(300, 4000, -100, 0.01, 0), door(9, 1)}},
		{Name: "the acknowledged one is unknown", Ack: 7, Tick: 1012, Entities: []fixtureEntity{player(1, 3000, 0, 1, 75)}},
		{Name: "nobody", Ack: 1012, Tick: 1014, Entities: []fixtureEntity{}},
	}}
	e := snapshotEncoder{}
	for i := range got.Cases {
		c := &got.Cases[i]
		s := newSnapshot(got.Kinds, c.Tick)
		for _, entity := range c.Entities {
			s.Add(entity.Kind, entity.ID, entity.Values...)
		}
		s.sort()
		s.inputSeq = c.InputSeq
		c.Bytes = e.encode(s, c.Ack, echo{c.HeardSeq, c.Held})
		// The file holds what a client should get: rounded, and in order.
		c.Entities = c.Entities[:0:0]
		for kind, list := range s.entities {
			for _, e := range list {
				values := make([]float64, len(e.values))
				for f, raw := range e.values {
					values[f] = got.Kinds[kind].Fields[f].fromRaw(raw)
				}
				c.Entities = append(c.Entities, fixtureEntity{Kind: kind, ID: e.id, Values: values})
			}
		}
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
	var want snapshotFixture
	readFixture(t, snapshotsFile, &want)
	for i := range want.Cases {
		if len(got.Cases) != len(want.Cases) || !reflect.DeepEqual(got.Cases[i].Bytes, want.Cases[i].Bytes) {
			t.Fatalf("%s: the format changed; if that is intended, run make fixtures", want.Cases[i].Name)
		}
	}
}

// The file is written by the TypeScript tests (make fixtures).
func TestDecodesInputsFromClient(t *testing.T) {
	t.Parallel()
	var fixture struct {
		Fields []Field `json:"fields"`
		Cases  []struct {
			Name   string `json:"name"`
			Ack    uint32 `json:"ack"`
			Inputs []struct {
				Seq    uint32    `json:"seq"`
				Saw    uint32    `json:"saw"`
				Values []float64 `json:"values"`
			} `json:"inputs"`
			Bytes []byte `json:"bytes"`
		} `json:"cases"`
	}
	readFixture(t, "testdata/inputs.json", &fixture)
	for _, c := range fixture.Cases {
		got, err := decodeInputs(fixture.Fields, c.Bytes)
		if err != nil {
			t.Fatalf("%s: %v", c.Name, err)
		}
		if got.ack != c.Ack || len(got.inputs) != len(c.Inputs) {
			t.Fatalf("%s: got %+v, want %+v", c.Name, got, c)
		}
		for i, want := range c.Inputs {
			// Exactly equal, not nearly: the client predicts with these very numbers.
			if got.inputs[i].seq != want.Seq || got.inputs[i].saw != want.Saw || !reflect.DeepEqual(got.inputs[i].values, want.Values) {
				t.Errorf("%s: got %+v, want %+v", c.Name, got.inputs[i], want)
			}
		}
	}
}

func readFixture(t *testing.T, name string, into any) {
	t.Helper()
	data, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, into); err != nil {
		t.Fatal(err)
	}
}

func TestFieldKeepsZeroAndBounds(t *testing.T) {
	t.Parallel()
	move := Range("move", -1, 1, 1.0/127)
	for _, v := range []float64{-1, 0, 1} {
		if got := move.fromRaw(move.toRaw(v)); got != v {
			t.Errorf("%v became %v", v, got)
		}
	}
	for v, want := range map[float64]float64{5: 1, -5: -1, math.Inf(1): 1, math.NaN(): -1} {
		if got := move.fromRaw(move.toRaw(v)); got != want {
			t.Errorf("%v became %v, want %v", v, got, want)
		}
	}
}

func FuzzDecodeInputs(f *testing.F) {
	fields := []Field{Range("move", -1, 1, 1.0/127), Angle("aim"), Count("slot", 5)}
	f.Add([]byte{})
	f.Add([]byte{0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff})
	f.Fuzz(func(t *testing.T, data []byte) {
		packet, err := decodeInputs(fields, data)
		if err != nil {
			return
		}
		for _, in := range packet.inputs {
			for i, v := range in.values {
				if !(v >= fields[i].Min && v <= fields[i].Max) {
					t.Fatalf("%s is out of range: %v", fields[i].Name, v)
				}
			}
		}
	})
}

// Reports the size and cost of one snapshot for a client whose last acknowledgement is
// four snapshots old, about 130 ms. Everyone moves all the time.
func BenchmarkSnapshot(b *testing.B) {
	kinds := testKinds()
	for _, players := range []int{10, 50, 100, 200} {
		b.Run(fmt.Sprintf("players=%d", players), func(b *testing.B) {
			e := snapshotEncoder{}
			var bytes int
			tick := uint32(0)
			for b.Loop() {
				tick += 2
				s := newSnapshot(kinds, tick)
				for id := range players {
					angle := float64(id) + float64(tick)/120
					s.Add(0, uint32(id+1), 1000+500*math.Cos(angle), 1000+500*math.Sin(angle), float64(tick/12*uint32(id%3))/9, 100)
				}
				bytes += len(e.encode(s, tick-min(tick, 8), echo{}))
			}
			b.ReportMetric(float64(bytes)/float64(b.N), "bytes/snapshot")
		})
	}
}
