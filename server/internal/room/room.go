// Package room runs one world in real time and shares it with its clients.
package room

import (
	"context"
	"sync"
	"time"

	"github.com/gunsurvival/gunsurvival/server/internal/game"
	"github.com/gunsurvival/gunsurvival/server/internal/protocol"
)

// snapshotEvery is in ticks: 30 snapshots per second.
const snapshotEvery = 2

type Room struct {
	mu      sync.Mutex // guards everything below
	world   *game.World
	clients map[*Client]struct{}
}

// Client is one player's seat in a room.
type Client struct {
	ID   game.PlayerID
	room *Room
	// Holds only the newest state: a slow client skips old ones instead of
	// falling further behind or slowing the room down.
	states chan *protocol.State
}

func New() *Room {
	return &Room{world: game.NewWorld(), clients: map[*Client]struct{}{}}
}

// Run ticks the world until ctx is done.
func (r *Room) Run(ctx context.Context) {
	t := time.NewTicker(time.Second / game.TickRate)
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

func (r *Room) Join() *Client {
	r.mu.Lock()
	defer r.mu.Unlock()
	c := &Client{ID: r.world.AddPlayer(), room: r, states: make(chan *protocol.State, 1)}
	r.clients[c] = struct{}{}
	return c
}

func (c *Client) Leave() {
	c.room.mu.Lock()
	defer c.room.mu.Unlock()
	delete(c.room.clients, c)
	c.room.world.RemovePlayer(c.ID)
}

func (c *Client) QueueInputs(inputs []game.Input) {
	c.room.mu.Lock()
	defer c.room.mu.Unlock()
	for _, in := range inputs {
		c.room.world.QueueInput(c.ID, in)
	}
}

// States delivers the world after every second tick.
func (c *Client) States() <-chan *protocol.State { return c.states }

func (r *Room) step() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.world.Step()
	if len(r.clients) == 0 || r.world.Tick()%snapshotEvery != 0 {
		return
	}
	state := protocol.Capture(r.world)
	for c := range r.clients {
		select {
		case <-c.states:
		default:
		}
		c.states <- state // never blocks: this is the only sender
	}
}
