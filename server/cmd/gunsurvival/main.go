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

	"github.com/gunsurvival/gunsurvival/server/internal/room"
	"github.com/gunsurvival/gunsurvival/server/internal/ws"
)

func main() {
	addr := flag.String("addr", ":8787", "listen address")
	static := flag.String("static", "", "directory with the built client (empty: do not serve it)")
	flag.Parse()
	log := slog.New(slog.NewTextHandler(os.Stderr, nil))
	if err := run(log, *addr, *static); err != nil {
		log.Error("server stopped", "err", err)
		os.Exit(1)
	}
}

func run(log *slog.Logger, addr, static string) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	r := room.New()
	mux := http.NewServeMux()
	mux.Handle("GET /ws", ws.Handler(r, log))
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
		if err := r.Run(ctx); err != nil {
			failed <- err
		}
	}()
	log.Info("listening", "addr", addr)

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
