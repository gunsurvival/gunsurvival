// Command tictactoe is the smallest turn-based game on netcode: two players, nine
// squares. client.test.ts plays it.
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/gunsurvival/gunsurvival/netcode"
	"github.com/gunsurvival/gunsurvival/netcode/ws"
)

// table is what players see. They get all of it after every move.
type table struct {
	Board  [9]netcode.PlayerID `json:"board"` // 0 is empty
	Turn   netcode.PlayerID    `json:"turn"`  // 0 while waiting for a second player
	Winner netcode.PlayerID    `json:"winner"`
}

type game struct {
	host    netcode.Host
	players []netcode.PlayerID
	table   table
}

func (g *game) Join(p netcode.PlayerID) ([]byte, error) {
	if len(g.players) == 2 {
		return nil, errors.New("the table is full")
	}
	g.players = append(g.players, p)
	if len(g.players) == 2 {
		g.table.Turn = g.players[0]
		g.host.Broadcast(g.view())
	}
	return g.view(), nil
}

func (g *game) Leave(p netcode.PlayerID) {
	if g.table.Turn != 0 && g.table.Winner == 0 {
		for _, other := range g.players {
			if other != p {
				g.table.Winner = other
			}
		}
		g.host.Broadcast(g.view())
	}
}

// Receive handles a move: the number of a square. Wrong moves are ignored.
func (g *game) Receive(p netcode.PlayerID, message []byte) {
	var square int
	if err := json.Unmarshal(message, &square); err != nil || square < 0 || square > 8 {
		return
	}
	if p != g.table.Turn || g.table.Winner != 0 || g.table.Board[square] != 0 {
		return
	}
	g.table.Board[square] = p
	if g.wins(p) {
		g.table.Winner = p
	}
	g.table.Turn = g.players[0] + g.players[1] - p
	g.host.Broadcast(g.view())
}

func (g *game) wins(p netcode.PlayerID) bool {
	for _, line := range [][3]int{{0, 1, 2}, {3, 4, 5}, {6, 7, 8}, {0, 3, 6}, {1, 4, 7}, {2, 5, 8}, {0, 4, 8}, {2, 4, 6}} {
		if g.table.Board[line[0]] == p && g.table.Board[line[1]] == p && g.table.Board[line[2]] == p {
			return true
		}
	}
	return false
}

func (g *game) view() []byte {
	data, err := json.Marshal(g.table)
	if err != nil {
		panic(err) // a table always encodes
	}
	return data
}

func main() {
	addr := flag.String("addr", ":8081", "listen address")
	flag.Parse()
	log := slog.New(slog.NewTextHandler(os.Stderr, nil))
	room := netcode.NewRoom(func(h netcode.Host) netcode.Game { return &game{host: h} })
	srv := &http.Server{Addr: *addr, Handler: ws.Handler(room, log), ReadHeaderTimeout: 5 * time.Second}
	log.Error("server stopped", "err", srv.ListenAndServe())
	os.Exit(1)
}
