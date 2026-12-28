// Package pull is about pull requests: how a wish of a player becomes a law. Somebody asks
// in their own words, a [Maintainer] writes the law or says why not, and a law that fails
// later goes back to the maintainer. Requests of one game are worked on one after the
// other, because each has to fit the laws that are in force by then.
package pull

import (
	"context"
	"slices"
	"time"
)

// State is how far a request is.
type State int

const (
	Open State = iota
	Reviewing
	Merged
	Closed
	Reverted
	Enacting // the game is about to announce it
)

const (
	maxWaiting = 5
	// maxFixes is how often a law that fails in the game gets repaired, before it is gone
	// for good.
	maxFixes = 2
	patience = 8 * time.Minute
)

// Request is what one player wants.
type Request struct {
	ID       uint32
	AuthorID uint32
	Author   string
	Text     string
	State    State
	// Comment is what the maintainer does right now, or says about it in the end.
	Comment string
	// Law is the name of the law that came of it.
	Law string
	// Ideas are what others could ask for next.
	Ideas []string
	// Cost is what the author paid, and gets back if nothing comes of it.
	Cost int
	// Failure is why a law of this request has to be repaired. nil for a new one.
	Failure *Failure

	fixes int
}

// Failure is a law whose code failed in the game.
type Failure struct{ Source, Reason string }

// Law is one that is in force.
type Law struct {
	ID, AuthorID   uint32
	Author, Source string
}

// Situation is the game at the moment when the maintainer begins.
type Situation struct {
	Players []string
	Laws    []Law
}

// Verdict ends a review.
type Verdict struct {
	// Source is the law, "" if there is none.
	Source string
	// Instead is the law of the same author that it replaces, or 0.
	Instead uint32
	// Comment is for the author.
	Comment string
	Ideas   []string
}

// Maintainer writes laws. It may take minutes, and stops when the context ends.
type Maintainer interface {
	Review(ctx context.Context, r *Request, now Situation, progress func(string)) Verdict
}

// Game is where laws come into force. Its methods run where the Desk runs.
type Game interface {
	Situation() Situation
	// Enact puts a law in force, now or a little later, and then calls done with its name.
	Enact(r *Request, v Verdict, done func(name string, err error))
	Refund(r *Request)
	// Tell everybody how it goes with a request.
	Tell(r *Request)
}

// Desk keeps the requests of one game. All its methods, and all that it calls but Review,
// have to run one at a time: do has to see to that for what comes back later.
type Desk struct {
	maintainer Maintainer
	game       Game
	do         func(func())

	lastID  uint32
	waiting []*Request
	working *Request
}

// NewDesk has no requests yet.
//
// @param do runs a function when nothing else of the game does.
func NewDesk(m Maintainer, g Game, do func(func())) *Desk {
	return &Desk{maintainer: m, game: g, do: do}
}

// Staffed tells whether anybody works here.
func (d *Desk) Staffed() bool { return d.maintainer != nil }

// CanOpen tells whether this author may ask for something now.
func (d *Desk) CanOpen(author uint32) bool {
	busy := func(r *Request) bool { return r != nil && r.AuthorID == author && r.Failure == nil }
	return d.Staffed() && len(d.waiting) < maxWaiting && !busy(d.working) && !slices.ContainsFunc(d.waiting, busy)
}

// Open takes a request.
func (d *Desk) Open(author uint32, name, text string, cost int) {
	d.lastID++
	d.queue(&Request{ID: d.lastID, AuthorID: author, Author: name, Text: text, Cost: cost})
}

// Fail brings back the request whose law was thrown out of the game.
func (d *Desk) Fail(r *Request, f Failure) {
	again := *r
	again.Failure, again.Cost = &f, 0
	again.fixes++
	if !d.Staffed() || again.fixes > maxFixes {
		again.State, again.Comment = Reverted, "It crashed in production. Rolled back."
		d.game.Tell(&again)
		return
	}
	d.queue(&again)
}

// All are the requests that nobody finished yet.
func (d *Desk) All() []*Request {
	if d.working == nil {
		return d.waiting
	}
	return append([]*Request{d.working}, d.waiting...)
}

func (d *Desk) queue(r *Request) {
	r.State, r.Comment = Open, ""
	d.waiting = append(d.waiting, r)
	d.game.Tell(r)
	d.next()
}

func (d *Desk) next() {
	if d.working != nil || len(d.waiting) == 0 {
		return
	}
	r := d.waiting[0]
	d.waiting = d.waiting[1:]
	d.working = r
	r.State = Reviewing
	d.game.Tell(r)
	now, copied := d.game.Situation(), *r
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), patience)
		defer cancel()
		v := d.maintainer.Review(ctx, &copied, now, func(comment string) {
			d.do(func() {
				if d.working == r && r.Comment != comment {
					r.Comment = comment
					d.game.Tell(r)
				}
			})
		})
		d.do(func() { d.finish(r, v) })
	}()
}

func (d *Desk) finish(r *Request, v Verdict) {
	r.State, r.Comment = Closed, v.Comment
	if v.Source == "" {
		d.close(r)
		return
	}
	d.game.Enact(r, v, func(name string, err error) {
		if err != nil {
			r.State, r.Comment = Closed, "Merge conflict. Somebody changed the laws in the meantime."
		} else {
			r.State, r.Law, r.Ideas = Merged, name, v.Ideas
		}
		d.close(r)
	})
}

func (d *Desk) close(r *Request) {
	d.working = nil
	if r.State == Closed {
		d.game.Refund(r)
		if r.Failure != nil {
			r.State = Reverted
		}
	}
	d.game.Tell(r)
	d.next()
}
