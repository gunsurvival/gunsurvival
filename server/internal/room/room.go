// Package room runs one world in real time and shares it with its clients.
package room

import (
	"context"
	"fmt"
	"sync"
	"time"

	"google.golang.org/protobuf/proto"

	pb "github.com/gunsurvival/gunsurvival/server/gen/gunsurvival/v1"
	"github.com/gunsurvival/gunsurvival/server/internal/game"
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
	// Holds only the newest snapshot: a slow client skips old ones instead of
	// falling further behind or slowing the room down.
	snapshots chan []byte
}

func New() *Room {
	return &Room{world: game.NewWorld(), clients: map[*Client]struct{}{}}
}

// Run ticks the world until ctx is done.
func (r *Room) Run(ctx context.Context) error {
	t := time.NewTicker(time.Second / game.TickRate)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-t.C:
			if err := r.step(); err != nil {
				return err
			}
		}
	}
}

func (r *Room) Join() *Client {
	r.mu.Lock()
	defer r.mu.Unlock()
	c := &Client{ID: r.world.AddPlayer(), room: r, snapshots: make(chan []byte, 1)}
	r.clients[c] = struct{}{}
	return c
}

func (c *Client) Leave() {
	c.room.mu.Lock()
	defer c.room.mu.Unlock()
	delete(c.room.clients, c)
	c.room.world.RemovePlayer(c.ID)
}

func (c *Client) ApplyInput(in game.Input) {
	c.room.mu.Lock()
	defer c.room.mu.Unlock()
	c.room.world.ApplyInput(c.ID, in)
}

// Snapshots delivers encoded ServerMessages.
func (c *Client) Snapshots() <-chan []byte { return c.snapshots }

func (r *Room) step() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.world.Step()
	if len(r.clients) == 0 || r.world.Tick()%snapshotEvery != 0 {
		return nil
	}
	// Everyone gets the same bytes, so encode once.
	data, err := proto.Marshal(snapshot(r.world))
	if err != nil {
		return fmt.Errorf("encode snapshot: %w", err)
	}
	for c := range r.clients {
		select {
		case <-c.snapshots:
		default:
		}
		c.snapshots <- data // never blocks: this is the only sender
	}
	return nil
}

func snapshot(w *game.World) *pb.ServerMessage {
	players := make([]*pb.Player, 0, len(w.Players()))
	for _, p := range w.Players() {
		players = append(players, &pb.Player{
			Id: uint32(p.ID), X: float32(p.X), Y: float32(p.Y), Aim: float32(p.Aim), InputSeq: p.InputSeq,
		})
	}
	return &pb.ServerMessage{Payload: &pb.ServerMessage_Snapshot{
		Snapshot: &pb.Snapshot{Tick: w.Tick(), Players: players},
	}}
}
