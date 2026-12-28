package maintainer

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/gunsurvival/gunsurvival/server/internal/pictures"
	"github.com/gunsurvival/gunsurvival/server/internal/pull"
	"github.com/gunsurvival/gunsurvival/server/internal/trial"
)

// Asks the real agent for laws, with make ask WISH="...". It only runs when asked to,
// because it costs money. Several wishes are split by |.
func TestLive(t *testing.T) { //nolint:paralleltest // it takes the port of the game server
	wishes, url := os.Getenv("WISH"), os.Getenv("DEN_URL")
	if wishes == "" || url == "" {
		t.Skip("needs WISH and DEN_URL")
	}
	store := pictures.NewStore(pictures.Painter{URL: os.Getenv("MODEL_BASE_URL"), Key: os.Getenv("MODEL_API_KEY"), Model: os.Getenv("IMAGE_MODEL")})
	mux := http.NewServeMux()
	mux.Handle("GET /pictures/{file}", store)
	origin := os.Getenv("PICTURE_ORIGIN")
	srv := &http.Server{Addr: strings.TrimPrefix(origin, "http://"), Handler: mux, ReadHeaderTimeout: time.Second}
	go func() { _ = srv.ListenAndServe() }()
	defer srv.Close()
	m := New(Config{
		URL: url, Model: os.Getenv("MODEL"), Pictures: store, PictureURL: origin + "/pictures/", Log: slog.New(slog.NewTextHandler(os.Stderr, nil)),
		Try: func(_ context.Context, c trial.Case) (*trial.Report, error) {
			r := trial.Run(c)
			t.Log(r)
			return r, nil
		},
	})
	for i, wish := range strings.Split(wishes, "|") {
		began := time.Now()
		v := m.Review(t.Context(), &pull.Request{ID: uint32(i + 1), Author: "Bean", Text: wish}, pull.Situation{Players: []string{"Bean", "Tí", "Bob"}},
			func(s string) { t.Logf("%.1fs %s", time.Since(began).Seconds(), s) })
		t.Logf("WISH %s\n%.1fs COMMENT %s\n%s", wish, time.Since(began).Seconds(), v.Comment, v.Source)
	}
}
