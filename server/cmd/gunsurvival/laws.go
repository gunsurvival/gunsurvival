package main

import (
	"cmp"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"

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
