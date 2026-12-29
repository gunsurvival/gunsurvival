// Command gunsurvival is the game server.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gunsurvival/gunsurvival/netcode/ws"
	"github.com/gunsurvival/gunsurvival/netcode/wt"
	"github.com/gunsurvival/gunsurvival/server/internal/banter"
	"github.com/gunsurvival/gunsurvival/server/internal/match"
)

func main() {
	addr := flag.String("addr", ":8787", "listen address: TCP for the page and WebSocket, UDP for WebTransport")
	static := flag.String("static", "", "directory with the built client (empty: do not serve it)")
	seed := flag.Uint64("seed", uint64(time.Now().UnixNano()), "which map to play; 0 is an empty one, for measurements")
	lawCost := flag.Int("law-cost", 100, "points that a new law costs: 5 for a player, 1 for a creature")
	points := flag.Int("points", 0, "points that everybody begins with, to try laws out")
	players := flag.Int("players", 40, "how many fit into the match, with those who only watch; 0 is no limit")
	bots := flag.Int("bots", 0, "fill up the match with bots, to so many who play")
	memory := flag.String("memory", "", "file in which bots keep what they remember of players (empty: they forget it when the server stops)")
	child := flag.String("child", "", "only do this task, with the input on stdin: the server runs itself like this")
	flag.Parse()
	log := slog.New(slog.NewTextHandler(os.Stderr, nil))
	if *child != "" {
		if err := runChild(*child, os.Stdin, os.Stdout); err != nil {
			log.Error("child failed", "err", err)
			os.Exit(1)
		}
		return
	}
	if err := run(log, *addr, *static, *memory, &match.Config{Seed: uint32(*seed), LawCost: *lawCost, Points: *points, Players: *players, Bots: *bots}); err != nil { //nolint:gosec // any number will do
		log.Error("server stopped", "err", err)
		os.Exit(1)
	}
}

func run(log *slog.Logger, addr, static, memory string, c *match.Config) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	mux := http.NewServeMux()
	who, err := lawyers(log, mux, addr)
	if err != nil {
		return err
	}
	c.Maintainer, c.Talker = who, talker(log)
	if c.Memory, err = banter.OpenMemory(memory); err != nil {
		return err //nolint:wrapcheck // it says what failed
	}
	defer save(log, c.Memory)
	go saveNowAndThen(ctx, log, c.Memory)
	r, isFull := match.NewRoom(c)
	quic, err := wt.Listen(ctx, addr, nil, r, log)
	if err != nil {
		return fmt.Errorf("start WebTransport: %w", err)
	}
	mux.Handle("GET /ws", ws.Handler(r, log))
	mux.Handle("GET /transport", quic.Info())
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		if isFull() {
			w.WriteHeader(http.StatusServiceUnavailable)
		}
	})
	if static != "" {
		mux.Handle("GET /", http.FileServer(http.Dir(static)))
	}
	srv := &http.Server{Addr: addr, Handler: mux, ReadHeaderTimeout: 5 * time.Second}

	failed := make(chan error, 2)
	go func() {
		if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
			failed <- err
		}
	}()
	go func() {
		if err := quic.Serve(ctx); err != nil {
			failed <- err
		}
	}()
	go r.Run(ctx)
	log.Info("listening", "addr", addr, "seed", c.Seed)

	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
		// Close, not Shutdown: open game sockets never become idle.
		if err := srv.Close(); err != nil {
			return fmt.Errorf("close server: %w", err)
		}
		return nil
	}
}
