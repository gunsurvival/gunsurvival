package protocol

import (
	"fmt"
	"testing"

	"github.com/gunsurvival/gunsurvival/server/internal/game"
)

func TestDecodeInputRejectsGarbage(t *testing.T) {
	t.Parallel()
	if _, _, err := DecodeInput([]byte{0xff, 0xff}); err == nil {
		t.Fatal("no error")
	}
}

func TestDecodeInputSkipsUnknownMessages(t *testing.T) {
	t.Parallel()
	// Field 15, empty message: a payload this version does not have.
	if _, ok, err := DecodeInput([]byte{15<<3 | 2, 0}); ok || err != nil {
		t.Fatalf("ok = %v, err = %v", ok, err)
	}
}

// Reports the cost of one snapshot by player count (docs/architecture.md, "When
// to change what").
func BenchmarkEncodeSnapshot(b *testing.B) {
	for _, players := range []int{10, 50, 100, 200} {
		b.Run(fmt.Sprintf("players=%d", players), func(b *testing.B) {
			w := game.NewWorld()
			for i := range players {
				id := w.AddPlayer()
				w.ApplyInput(id, game.Input{Seq: 100_000, MoveX: 1, Aim: float64(i)})
			}
			var size int
			for b.Loop() {
				data, err := EncodeSnapshot(w)
				if err != nil {
					b.Fatal(err)
				}
				size = len(data)
			}
			b.ReportMetric(float64(size), "bytes/snapshot")
		})
	}
}
