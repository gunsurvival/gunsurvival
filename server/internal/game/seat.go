package game

import (
	"cmp"
	"maps"
	"slices"

	"github.com/mlange-42/ark/ecs"

	"github.com/gunsurvival/gunsurvival/server/internal/rules"
)

type PlayerID uint32

// crownStreak is how many kills in one life make somebody the leader.
const crownStreak = 3

// Seat is somebody who is connected. They watch until they play.
type Seat struct {
	ID     PlayerID
	Name   string
	Kills  int
	Streak int // kills since the last death
	// Points pay for new laws.
	Points int
	// Bot is nobody. It saves no points, and is not worth many.
	Bot bool
	// guided is whoever a bot plays: laws tell it what to do, in order.
	guided bool
	order  *order

	entity ecs.Entity // zero while they watch
	// watching is who the camera follows while the player is dead or watches.
	watching PlayerID
	// status is how they stand in each law, by its ID, and told what they know of that.
	status, told map[uint32]string
	// kept is what they come back with, if the dead lose nothing.
	kept *kept
}

type kept struct {
	slots   [2]rules.Held
	slot    int
	runtime Runtime
}

// News is a death, for everyone to laugh at.
type News struct {
	Victim PlayerID
	By     Blame
	// Dethroned tells that the victim wore the crown.
	Dethroned bool
	// Points are what the killer got for it.
	Points int
}

func (w *World) Seats() []*Seat { return w.seats }

// Leader wears the crown, 0 for nobody.
func (w *World) Leader() PlayerID { return w.leader }

// TakeNews returns what happened since the last call.
func (w *World) TakeNews() (news []News, rosterChanged bool) {
	news, rosterChanged = w.news, w.rosterChanged
	w.news, w.rosterChanged = nil, false
	return news, rosterChanged
}

// statusEvery is how many ticks a change of a status may wait.
const statusEvery = rules.TickRate / 5

// Status is how a player stands in a law.
type Status struct {
	Player PlayerID
	Law    uint32
	Text   string
}

// TakeStatuses returns those that changed since the last call. Only that player needs to know.
func (w *World) TakeStatuses() (changed []Status) {
	if w.tick%statusEvery != 0 {
		return nil
	}
	for _, s := range w.seats {
		for _, r := range w.rulings {
			if text := s.status[r.ID]; text != s.told[r.ID] {
				changed = append(changed, Status{s.ID, r.ID, text})
			}
		}
		// Without those of laws that are over.
		maps.DeleteFunc(s.status, func(id uint32, _ string) bool {
			return !slices.ContainsFunc(w.rulings, func(r *Ruling) bool { return r.ID == id })
		})
		s.told = maps.Clone(s.status)
	}
	return changed
}

// Join gives somebody a seat to watch from.
func (w *World) Join(id PlayerID) {
	if i, taken := w.find(id); !taken {
		w.seats = slices.Insert(w.seats, i, &Seat{ID: id})
		w.rosterChanged = true
	}
}

// Hire gives a bot a seat, and it plays at once.
func (w *World) Hire(id PlayerID, name string) {
	w.Join(id)
	w.seat(id).Bot = true
	w.Guide(id)
	w.Play(id, name)
}

// Away is for a player who lost their connection. They stand there, for everybody to see.
func (w *World) Away(id PlayerID) { w.status(id, "504 Gateway Timeout", 30) }

// Return is for a player who has a connection again.
func (w *World) Return(id PlayerID) {
	w.status(id, "200 OK", 2)
	w.rosterChanged = true // they may have forgotten who is here
	if s := w.seat(id); s != nil {
		s.told = nil
	}
}

func (w *World) status(id PlayerID, text string, seconds int) {
	if s := w.seat(id); s != nil && w.alive(s) {
		w.shouts = append(w.shouts, Shout{Player: id, Text: text, Ticks: seconds * rules.TickRate})
	}
}

// Leave takes the player out of the world. What they carried stays behind.
func (w *World) Leave(id PlayerID) {
	i, ok := w.find(id)
	if !ok {
		return
	}
	s := w.seats[i]
	if w.alive(s) {
		w.dropLoot(*w.place.Get(s.entity), w.lootOf(s.entity))
	}
	w.seats = slices.Delete(w.seats, i, i+1)
	if s.entity != (ecs.Entity{}) {
		w.remove(s.entity)
		s.entity = ecs.Entity{} // a decoy may still ask
	}
	w.flush()
	w.crown()
	w.want()
	w.rosterChanged = true
}

// Play puts somebody who watches into the world.
func (w *World) Play(id PlayerID, name string) {
	i, ok := w.find(id)
	if !ok || w.seats[i].entity != (ecs.Entity{}) {
		return
	}
	s := w.seats[i]
	s.Name = name
	s.entity = w.newPlayer(s)
	w.sanitize(name)
	w.want()
	w.hook("on_join", w.thingOf(s.entity))
	w.flush()
	w.rosterChanged = true
}

// NameOf is "" for who does not play.
func (w *World) NameOf(id PlayerID) string {
	if s := w.seat(id); s != nil {
		return s.Name
	}
	return ""
}

// Pay adds points, or takes some if there are enough.
func (w *World) Pay(id PlayerID, points int) bool {
	s := w.seat(id)
	if s == nil || s.Points+points < 0 {
		return false
	}
	w.earn(s, points)
	return true
}

func (w *World) find(id PlayerID) (int, bool) {
	return slices.BinarySearchFunc(w.seats, id, func(s *Seat, id PlayerID) int { return cmp.Compare(s.ID, id) })
}

func (w *World) seat(id PlayerID) *Seat {
	if i, ok := w.find(id); ok {
		return w.seats[i]
	}
	return nil
}

func (w *World) alive(s *Seat) bool {
	return s != nil && s.entity != (ecs.Entity{}) && w.health.Get(s.entity).Now > 0
}

// crown finds the leader: the longest streak, and whoever had it first.
func (w *World) crown() {
	best := crownStreak - 1
	if s := w.seat(w.leader); s != nil && s.Streak > best {
		best = s.Streak
	} else {
		w.leader = 0
	}
	for _, s := range w.seats {
		if s.Streak > best {
			best, w.leader = s.Streak, s.ID
		}
	}
}

func (w *World) focus(s *Seat) rules.Place {
	if w.alive(s) {
		return *w.place.Get(s.entity)
	}
	// Watch whoever killed them, or else the leader, or anybody.
	for _, id := range []PlayerID{s.watching, w.leader} {
		if other := w.seat(id); other != nil && w.alive(other) {
			return *w.place.Get(other.entity)
		}
	}
	if s.entity != (ecs.Entity{}) {
		return *w.place.Get(s.entity)
	}
	for _, other := range w.seats {
		if w.alive(other) {
			s.watching = other.ID
			return *w.place.Get(other.entity)
		}
	}
	return rules.Place{X: w.Map.Size / 2, Y: w.Map.Size / 2}
}
