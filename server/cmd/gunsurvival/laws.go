package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/exec"
	"time"

	"github.com/gunsurvival/gunsurvival/server/internal/maintainer"
	"github.com/gunsurvival/gunsurvival/server/internal/pictures"
	"github.com/gunsurvival/gunsurvival/server/internal/pull"
	"github.com/gunsurvival/gunsurvival/server/internal/trial"
)

const (
	trialTimeout = 20 * time.Second
	trialMemory  = 1 << 30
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
	})
	mux.Handle("GET /pictures/{file}", store)
	return maintainer.New(maintainer.Config{
		URL: url, Model: os.Getenv("MODEL"), Try: tryInChild, Pictures: store,
		PictureURL: "http://127.0.0.1:" + port + "/pictures/", Log: log,
	}), nil
}

// tryInChild plays a law in a process of its own, because Starlark can count steps but not
// memory: a law that eats all of it takes only the child down.
func tryInChild(ctx context.Context, c trial.Case) (*trial.Report, error) {
	self, err := os.Executable()
	if err != nil {
		return nil, fmt.Errorf("find this program: %w", err)
	}
	input, err := json.Marshal(c)
	if err != nil {
		return nil, fmt.Errorf("write the case: %w", err)
	}
	ctx, cancel := context.WithTimeout(ctx, trialTimeout)
	defer cancel()
	var output bytes.Buffer
	child := exec.CommandContext(ctx, self, "-trial")
	child.Stdin, child.Stdout, child.Env = bytes.NewReader(input), &output, []string{}
	if err = child.Run(); err != nil {
		if exit, ok := errors.AsType[*exec.ExitError](err); ok || ctx.Err() != nil {
			return &trial.Report{Problems: []string{fmt.Sprintf("it used too much memory or time (%v)", exit)}}, nil
		}
		return nil, fmt.Errorf("play it: %w", err)
	}
	report := &trial.Report{}
	if err = json.Unmarshal(output.Bytes(), report); err != nil {
		return nil, fmt.Errorf("read the report: %w", err)
	}
	return report, nil
}

// runTrial is what the child does.
func runTrial(from io.Reader, to io.Writer) error {
	if err := limitMemory(trialMemory); err != nil {
		return err
	}
	var c trial.Case
	if err := json.NewDecoder(from).Decode(&c); err != nil {
		return fmt.Errorf("read the case: %w", err)
	}
	if err := json.NewEncoder(to).Encode(trial.Run(c)); err != nil {
		return fmt.Errorf("write the report: %w", err)
	}
	return nil
}
