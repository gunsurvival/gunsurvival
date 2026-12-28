package netcode

import (
	"cmp"
	"context"
	"crypto/rand"
	"fmt"
	"slices"
	"sync"
	"time"
)

// PlayerID is a player's seat in a room. It is never used again.
type PlayerID uint32

// Game holds the rules of a game. The room calls its methods one at a time, so it needs
// no locks.
type Game interface {
	// Join adds a player. The room sends them the welcome message before anything
	// else, so what the game sends them from inside Join is lost: put it in the welcome.
	Join(p PlayerID) (welcome []byte, err error)
	Leave(p PlayerID)
	// Receive handles a message from a player: a move in a turn-based game. Messages arrive
	// for certain and in order. They come from an untrusted client.
	Receive(p PlayerID, message []byte)
}

// Returner is a game that keeps the seats of players who lost their connection. Who comes
// back in time is the same player as before.
type Returner interface {
	Game
	// Patience is how long a seat waits. After that, Leave is called.
	Patience() time.Duration
	// Away tells that a player has no connection now.
	Away(p PlayerID)
	// Return is called instead of Join. The client may have forgotten everything, so it gets
	// the same welcome. Away may not have been called: a reloaded page can be faster than
	// the end of its old connection.
	Return(p PlayerID) (welcome []byte, err error)
}

// Host is what a game can do to its room. Send and Broadcast may only be called while
// the room is calling the game, or inside Do.
type Host interface {
	Send(to PlayerID, message []byte)
	Broadcast(message []byte)
	// Do runs f when no other call into the game is running: for a timer that ends a turn.
	// Do not call it from inside the game's own methods.
	Do(f func())
}

// Simulation is a game that moves on by itself.
type Simulation interface {
	Game
	// Apply plays what a player did during one tick, with the values in the order of
	// [Realtime.Input]. A player who sends nothing gets no call. For the client to predict its
	// own player, Apply alone must decide what an input does to that player.
	//
	// The player acted on a world that was behind ticks old by now: that is where to look for
	// what they aimed at. It is the client's word, so limit how far you go back.
	Apply(p PlayerID, input []float64, behind int)
	// Step moves everything else on by one tick.
	Step()
	// Capture adds to s what this player may know. What it leaves out never reaches their
	// computer, so no cheat can show it.
	Capture(p PlayerID, s *Snapshot)
}

// Realtime describes a simulation to the room and to the clients.
type Realtime struct {
	TickRate int // per second
	// SnapshotEvery is in ticks.
	SnapshotEvery int
	Input         []Field
	Entities      []Kind
}

// maxWaitingMessages is how many messages may wait for a slow client before it is
// disconnected.
const maxWaitingMessages = 256

// Room runs one game for its players.
type Room struct {
	realtime *Realtime // nil for a turn-based game

	mu     sync.Mutex // guards everything below, and every call into the game
	game   Game
	sim    Simulation // the same as game, or nil
	tick   uint32
	nextID PlayerID
	seats  []*seat // ordered by player
}

type seat struct {
	player PlayerID
	// ticket brings the player back to this seat, once. "" if the game waits for nobody.
	ticket string
	// away seats have no connection.
	away bool
	// taken is closed when the player came back on another connection.
	taken  chan struct{}
	inputs inputBuffer
	// messages is closed when the client is too slow to take them.
	messages chan []byte
	overflow bool
	// snapshots holds only the newest: a slow client skips old ones instead of falling
	// further behind or slowing the room down.
	snapshots chan *Snapshot
}

// NewRoom makes a room for a turn-based game.
func NewRoom(newGame func(Host) Game) *Room {
	r := &Room{}
	r.game = newGame(r)
	return r
}

// NewRealtimeRoom makes a room for a simulation. Nothing moves until [Room.Run].
func NewRealtimeRoom(realtime Realtime, newSimulation func(Host) Simulation) *Room {
	r := &Room{realtime: &realtime}
	r.sim = newSimulation(r)
	r.game = r.sim
	return r
}

// Run moves the simulation on until ctx is done. A turn-based room does not need it.
func (r *Room) Run(ctx context.Context) {
	if r.realtime == nil {
		<-ctx.Done()
		return
	}
	t := time.NewTicker(time.Second / time.Duration(r.realtime.TickRate))
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			r.step()
		}
	}
}

func (r *Room) step() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.tick++
	for _, s := range r.seats {
		s.inputs.next(func(in input) { r.sim.Apply(s.player, in.values, r.behind(in)) })
	}
	r.sim.Step()
	if len(r.seats) == 0 || int(r.tick)%r.realtime.SnapshotEvery != 0 {
		return
	}

	for _, s := range r.seats {
		if s.away {
			continue
		}
		snapshot := newSnapshot(r.realtime.Entities, r.tick)
		r.sim.Capture(s.player, snapshot)
		snapshot.sort()
		snapshot.inputSeq = s.inputs.seq
		select {
		case <-s.snapshots:
		default:
		}
		s.snapshots <- snapshot // never blocks: this is the only sender
	}
}

// behind is how many ticks ago the world was as the player saw it.
func (r *Room) behind(in input) int {
	if in.saw == 0 || in.saw > r.tick {
		return 0
	}
	return int(r.tick - in.saw)
}

// join seats a new player, or one who comes back with a ticket.
func (r *Room) join(ticket string) (*seat, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	returner, returns := r.game.(Returner)
	place := -1
	if returns && ticket != "" {
		place = slices.IndexFunc(r.seats, func(s *seat) bool { return s.ticket == ticket })
	}
	s := &seat{
		taken:     make(chan struct{}),
		messages:  make(chan []byte, maxWaitingMessages),
		snapshots: make(chan *Snapshot, 1),
	}
	if r.realtime != nil {
		s.inputs.second = r.realtime.TickRate
	}
	if returns {
		s.ticket = rand.Text()
	}
	enter := r.game.Join
	if place >= 0 {
		s.player, enter = r.seats[place].player, returner.Return
	} else {
		r.nextID++
		s.player = r.nextID
	}
	hello, err := r.hello(s)
	if err != nil {
		return nil, err
	}
	s.messages <- hello
	welcome, err := enter(s.player)
	if err != nil {
		return nil, fmt.Errorf("join: %w", err)
	}
	s.messages <- welcome
	if place >= 0 {
		close(r.seats[place].taken)
		r.seats[place] = s
	} else {
		r.seats = append(r.seats, s)
	}
	return s, nil
}

// disconnect is the end of a connection: of the seat too, unless the game waits.
func (r *Room) disconnect(s *seat) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if i, ok := r.find(s.player); !ok || r.seats[i] != s {
		return // they are back already
	}
	returner, ok := r.game.(Returner)
	if !ok {
		r.leave(s)
		return
	}
	s.away = true
	returner.Away(s.player)
	time.AfterFunc(returner.Patience(), func() {
		r.mu.Lock()
		defer r.mu.Unlock()
		r.leave(s)
	})
}

func (r *Room) leave(s *seat) {
	if i, ok := r.find(s.player); ok && r.seats[i] == s {
		r.seats = slices.Delete(r.seats, i, i+1)
		r.game.Leave(s.player)
	}
}

func (r *Room) receive(s *seat, message []byte) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.game.Receive(s.player, message)
}

func (r *Room) queue(s *seat, inputs []input) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, in := range inputs {
		s.inputs.add(in)
	}
}

// Send implements [Host].
func (r *Room) Send(to PlayerID, message []byte) {
	if i, ok := r.find(to); ok {
		r.seats[i].send(message)
	}
}

// Broadcast implements [Host].
func (r *Room) Broadcast(message []byte) {
	for _, s := range r.seats {
		s.send(message)
	}
}

// Do implements [Host].
func (r *Room) Do(f func()) {
	r.mu.Lock()
	defer r.mu.Unlock()
	f()
}

func (s *seat) send(message []byte) {
	if s.overflow || s.away {
		return
	}
	select {
	case s.messages <- message:
	default:
		s.overflow = true
		close(s.messages)
	}
}

func (r *Room) find(p PlayerID) (int, bool) {
	return slices.BinarySearchFunc(r.seats, p, func(s *seat, p PlayerID) int {
		return cmp.Compare(s.player, p)
	})
}
