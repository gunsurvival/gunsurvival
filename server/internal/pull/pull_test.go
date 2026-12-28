package pull

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
)

type maintainer func(r Request) Verdict

func (m maintainer) Review(_ context.Context, r *Request, _ Situation, progress func(string)) Verdict {
	progress("reading")
	return m(*r)
}

type world struct {
	enacted  []string
	refunded int
	states   []State
	requests []*Request
}

func (*world) Situation() Situation { return Situation{} }
func (w *world) Refund(r *Request)  { w.refunded += r.Cost }
func (w *world) Tell(r *Request)    { w.states = append(w.states, r.State) }
func (w *world) Enact(r *Request, v Verdict, done func(string, error)) {
	source := v.Source
	if source == "bad" {
		done("", errors.New("bad"))
		return
	}
	w.enacted = append(w.enacted, source)
	w.requests = append(w.requests, r)
	done("name of "+source, nil)
}

func (w *world) last() State { return w.states[len(w.states)-1] }

func TestDesk(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		calls := make(chan func())
		w := &world{}
		// Whatever comes back later runs here, like in a room.
		settle := func() {
			for {
				synctest.Wait()
				select {
				case f := <-calls:
					f()
				default:
					return
				}
			}
		}
		d := NewDesk(maintainer(func(r Request) Verdict {
			if r.Failure != nil {
				return Verdict{Source: "fixed"}
			}
			if r.Text == "no" {
				return Verdict{Comment: "never"}
			}
			return Verdict{Source: r.Text}
		}), w, func(f func()) { calls <- f })

		d.Open(1, "Bean", "chickens", 10)
		if d.CanOpen(1) || !d.CanOpen(2) {
			t.Fatal("one at a time for each, but not for all")
		}
		d.Open(2, "Bob", "no", 10)
		d.Open(3, "Eve", "bad", 10)
		settle()
		if len(w.enacted) != 1 || w.enacted[0] != "chickens" || w.refunded != 20 || w.last() != Closed || !d.CanOpen(1) {
			t.Fatalf("enacted %v, refunded %d, states %v", w.enacted, w.refunded, w.states)
		}
		for range maxFixes {
			d.Fail(w.requests[len(w.requests)-1], Failure{"chickens", "crash"})
			settle()
		}
		if len(w.enacted) != 1+maxFixes || w.last() != Merged {
			t.Fatalf("not repaired: %v, %v", w.enacted, w.states)
		}
		d.Fail(w.requests[len(w.requests)-1], Failure{"fixed", "crash"})
		settle()
		if len(w.enacted) != 1+maxFixes || w.last() != Reverted || w.refunded != 20 {
			t.Fatalf("repaired forever: %v, %v", w.enacted, w.states)
		}
	})
}

func TestNobodyThere(t *testing.T) {
	t.Parallel()
	if d := NewDesk(nil, &world{}, nil); d.Staffed() || d.CanOpen(1) {
		t.Fatal("nobody works here")
	}
}
