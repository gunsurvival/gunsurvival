package main

import (
	"cmp"
	"context"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"time"

	"github.com/gunsurvival/gunsurvival/server/internal/banter"
	"github.com/gunsurvival/gunsurvival/server/internal/maintainer"
	"github.com/gunsurvival/gunsurvival/server/internal/pictures"
	"github.com/gunsurvival/gunsurvival/server/internal/pull"
)

// lawyers sets up what players need to make laws, if the environment names a den runtime.
// Without one the game is the same, but nobody can add laws.
func lawyers(log *slog.Logger, mux *http.ServeMux, addr string) (pull.Maintainer, error) {
	url := os.Getenv("DEN_URL")
	if url == "" {
		log.Info("no DEN_URL: players cannot make laws")
		return nil, nil //nolint:nilnil // nobody is there
	}
	_, port, err := net.SplitHostPort(addr)
	if err != nil {
		return nil, fmt.Errorf("read the listen address: %w", err)
	}
	store := pictures.NewStore(pictures.Painter{
		URL: os.Getenv("MODEL_BASE_URL"), Key: os.Getenv("MODEL_API_KEY"), Model: os.Getenv("IMAGE_MODEL"),
	}, paintInChild)
	mux.Handle("GET /pictures/{file}", store)
	return maintainer.New(&maintainer.Config{
		URL: url, Quick: maintainer.Mind{Model: os.Getenv("MODEL"), Effort: "low"},
		Careful: maintainer.Mind{Model: cmp.Or(os.Getenv("CAREFUL_MODEL"), os.Getenv("MODEL")), Effort: "medium"},
		Try:     tryInChild, Pictures: store,
		PictureURL: "http://127.0.0.1:" + port + "/pictures/", Log: log,
	}), nil
}

// talker is who writes for the bots: a model if there is one, or else a few reflexes.
func talker(log *slog.Logger) banter.Talker {
	url, model := os.Getenv("MODEL_BASE_URL"), cmp.Or(os.Getenv("CHAT_MODEL"), os.Getenv("MODEL"))
	if url == "" || model == "" {
		log.Info("no MODEL_BASE_URL or no model: bots only know a few words")
		return banter.Reflexes{}
	}
	return &banter.Model{URL: url, Key: os.Getenv("MODEL_API_KEY"), Name: model, Log: log}
}

func saveNowAndThen(ctx context.Context, log *slog.Logger, m *banter.Memory) {
	const now = 20 * time.Second
	for tick := time.NewTicker(now); ; {
		select {
		case <-tick.C:
			save(log, m)
		case <-ctx.Done():
			tick.Stop()
			return
		}
	}
}

func save(log *slog.Logger, m *banter.Memory) {
	if err := m.Save(); err != nil {
		log.Warn("bots will forget", "err", err)
	}
}
