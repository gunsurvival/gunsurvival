package game

import (
	"slices"
	"testing"
)

func TestWhoeverCanPayForAWishIsWanted(t *testing.T) {
	t.Parallel()
	w := newDuel(1500)
	w.WishPrice = 100
	w.TakeWarnings()
	w.Pay(target, 99)
	if v := w.See(shooter); len(v.Beacons) != 0 {
		t.Fatal("wanted for 99 points")
	}
	w.Pay(target, 6)
	if v := w.See(shooter); len(v.Beacons) != 1 || !w.See(target).Self.Wanted {
		t.Fatalf("not wanted: %v", v.Beacons)
	}
	w.Pay(shooter, 200)
	if got := w.TakeWarnings(); !slices.Equal(got, []Warning{{Wish, target}}) {
		t.Fatalf("one at a time, but got %v", got)
	}

	// A kill takes a fifth, and then it is the next one's turn.
	w.TakeNews()
	w.hurt(w.seat(target).entity, 1000, Blame{Player: shooter})
	w.flush()
	news, _ := w.TakeNews()
	if len(news) != 1 || news[0].Points != 26 || w.seat(target).Points != 84 || w.seat(shooter).Points != 226 {
		t.Fatalf("news %v, left %d, killer %d", news, w.seat(target).Points, w.seat(shooter).Points)
	}
	if got := w.TakeWarnings(); !slices.Equal(got, []Warning{{Wish, shooter}}) {
		t.Fatalf("then %v", got)
	}
	w.Leave(shooter)
	if w.wanted != 0 {
		t.Fatal("wanted, but gone")
	}
}
