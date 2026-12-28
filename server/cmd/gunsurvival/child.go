package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"time"

	"github.com/gunsurvival/gunsurvival/server/internal/pictures"
	"github.com/gunsurvival/gunsurvival/server/internal/trial"
)

// What strangers had written for them runs in a child: this program again, with one of these
// tasks. Neither Starlark nor the SVG painter can be stopped from the outside or knows how much
// memory it takes, but a process can be killed.
const (
	trialTask    = "trial"
	trialTimeout = 20 * time.Second
	paintTask    = "paint"
	paintTimeout = 6 * time.Second
	childMemory  = 1 << 30
)

// errKilled means that the child took too much of something.
var errKilled = errors.New("it used too much memory or time")

// painting is what a painter hands back.
type painting struct {
	PNG     []byte
	Problem string
}

func tryInChild(ctx context.Context, c trial.Case) (*trial.Report, error) {
	report := &trial.Report{}
	err := inChild(ctx, trialTask, trialTimeout, c, report)
	if errors.Is(err, errKilled) {
		return &trial.Report{Problems: []string{err.Error()}}, nil
	}
	return report, err
}

func paintInChild(ctx context.Context, source string) ([]byte, error) {
	var p painting
	if err := inChild(ctx, paintTask, paintTimeout, source, &p); err != nil {
		return nil, err
	}
	if p.Problem != "" {
		return nil, errors.New(p.Problem)
	}
	return p.PNG, nil
}

func inChild(ctx context.Context, task string, timeout time.Duration, in, out any) error {
	self, err := os.Executable()
	if err != nil {
		return fmt.Errorf("find this program: %w", err)
	}
	input, err := json.Marshal(in)
	if err != nil {
		return fmt.Errorf("write the input: %w", err)
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	var output bytes.Buffer
	child := exec.CommandContext(ctx, self, "-child", task)
	child.Stdin, child.Stdout, child.Env = bytes.NewReader(input), &output, []string{}
	if err = child.Run(); err != nil {
		if _, ok := errors.AsType[*exec.ExitError](err); ok || ctx.Err() != nil {
			return fmt.Errorf("%w (%w)", errKilled, err)
		}
		return fmt.Errorf("start it: %w", err)
	}
	if err = json.Unmarshal(output.Bytes(), out); err != nil {
		return fmt.Errorf("read the output: %w", err)
	}
	return nil
}

// runChild is what the child does.
func runChild(task string, from io.Reader, to io.Writer) error {
	if err := limitMemory(childMemory); err != nil {
		return err
	}
	switch task {
	case trialTask:
		return answer(from, to, func(c trial.Case) any { return trial.Run(c) })
	case paintTask:
		return answer(from, to, func(source string) any {
			data, err := pictures.Rasterize(context.Background(), source)
			if err != nil {
				return painting{Problem: err.Error()}
			}
			return painting{PNG: data}
		})
	default:
		return fmt.Errorf("there is no task %q", task)
	}
}

func answer[T any](from io.Reader, to io.Writer, do func(T) any) error {
	var in T
	if err := json.NewDecoder(from).Decode(&in); err != nil {
		return fmt.Errorf("read the input: %w", err)
	}
	if err := json.NewEncoder(to).Encode(do(in)); err != nil {
		return fmt.Errorf("write the output: %w", err)
	}
	return nil
}
