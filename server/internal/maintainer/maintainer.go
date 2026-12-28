// Package maintainer is the agent that reviews pull requests of players: a model in a den
// runtime (https://github.com/den-agent/den), which writes laws in its sandbox and runs the
// tools of this package. den keeps no secret and reaches nothing: pictures and trials
// happen here.
package maintainer

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/den-agent/den/agent"
	"github.com/den-agent/den/api"
	"github.com/den-agent/den/client"

	"github.com/gunsurvival/gunsurvival/server/internal/law"
	"github.com/gunsurvival/gunsurvival/server/internal/pictures"
	"github.com/gunsurvival/gunsurvival/server/internal/pull"
	"github.com/gunsurvival/gunsurvival/server/internal/trial"
)

const (
	maxSource  = 64 << 10
	maxComment = 160
	// attempts is how often a turn is started again after the gateway failed.
	attempts = 2
)

var picturePattern = regexp.MustCompile(`pic:([0-9a-f]*)`)

// Try plays a law somewhere where it can do no harm.
type Try func(ctx context.Context, c trial.Case) (*trial.Report, error)

// Config is what a maintainer needs.
type Config struct {
	// URL of den, such as http://127.0.0.1:8786.
	URL string
	// Model at den's gateway, "" for den's default.
	Model    string
	Try      Try
	Pictures *pictures.Store
	// PictureURL is where den gets a picture to look at, before "<id>.png".
	PictureURL string
	Log        *slog.Logger
}

// Maintainer is a [pull.Maintainer].
type Maintainer struct {
	config       Config
	den          *client.Client
	instructions string
}

// New does not talk to den yet.
func New(c Config) *Maintainer {
	return &Maintainer{config: c, den: &client.Client{URL: strings.TrimSuffix(c.URL, "/") + "/invocations", Log: c.Log}, instructions: instructions()}
}

// Review runs one turn of the agent. It ends as soon as the agent merged or closed.
func (m *Maintainer) Review(ctx context.Context, r *pull.Request, now pull.Situation, progress func(string)) pull.Verdict {
	return m.insist(ctx, r, now, progress, func(v *review) error { return m.turn(ctx, r, now, v) })
}

func (m *Maintainer) insist(ctx context.Context, r *pull.Request, now pull.Situation, progress func(string), turn func(*review) error) pull.Verdict {
	log := m.config.Log.With("pull_request", r.ID)
	began := time.Now()
	var passed attempt
	for i := range attempts {
		v := &review{maintainer: m, now: now, author: r.AuthorID, progress: progress}
		err := turn(v)
		if v.verdict != nil {
			log.InfoContext(ctx, "reviewed", "text", r.Text, "merged", v.verdict.Source != "", "comment", v.verdict.Comment, "tests", v.tests, "took", time.Since(began).Round(time.Second))
			return *v.verdict
		}
		log.WarnContext(ctx, "review failed", "attempt", i, "err", err, "tests", v.tests)
		if v.passed.source != "" {
			passed = v.passed
		}
		if ctx.Err() != nil {
			break
		}
	}
	// It was still polishing. What passed is better than nothing for a hundred points.
	if passed.source != "" {
		return pull.Verdict{Source: passed.source, Instead: passed.instead, Comment: "Shipped at the deadline, like everything else."}
	}
	return pull.Verdict{Comment: "The Maintainer is on vacation. Points refunded."}
}

func (m *Maintainer) turn(ctx context.Context, r *pull.Request, now pull.Situation, v *review) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	request := api.TurnRequest{
		ConversationID: rand.Text() + rand.Text(), TurnID: rand.Text(), Instructions: m.instructions,
		History: []agent.Message{{Role: agent.RoleUser, Context: contextOf(now), Content: wishOf(r)}},
		Model:   m.config.Model, Vision: m.config.Model != "",
	}
	if deadline, ok := ctx.Deadline(); ok {
		request.Deadline = deadline
	}
	v.done = cancel
	stream, err := m.den.Start(ctx, request, v.lawTools(), v.pictureTools())
	if err != nil {
		return fmt.Errorf("start: %w", err)
	}
	defer stream.Close()
	for e := range stream.Events() {
		if e.Type == agent.EventStepFailed {
			m.config.Log.WarnContext(ctx, "model call failed", "err", e.Err)
		}
		if e.Type == agent.EventToolCall && strings.Contains(e.Input, ".star") && strings.Contains(e.Input, "<<") {
			v.progress("Writing the law")
		}
	}
	result, err := stream.Result()
	if err != nil {
		return fmt.Errorf("follow: %w", err)
	}
	if result.Error != "" {
		return errors.New(result.Error)
	}
	return errors.New("it ended without a verdict")
}

// review is one turn in progress. den runs a turn's calls one after the other.
type review struct {
	maintainer *Maintainer
	now        pull.Situation
	author     uint32
	progress   func(string)
	done       func()

	tests   int
	passed  attempt // that passed last
	verdict *pull.Verdict
}

// attempt is a law on trial.
type attempt struct {
	source  string
	instead uint32
}

type testInput struct {
	File    client.File `json:"file"              jsonschema:"the law, such as /workspace/law.star"`
	Instead uint32      `json:"instead,omitempty" jsonschema:"the number of a law in force by the same author that this one replaces. Leave it out for a law on top of the others"`
}

type mergeInput struct {
	File    client.File `json:"file"              jsonschema:"the law, such as /workspace/law.star"`
	Instead uint32      `json:"instead,omitempty" jsonschema:"as in test"`
	Comment string      `json:"comment"           jsonschema:"one short sentence to the author, in their language"`
	Ideas   string      `json:"ideas"             jsonschema:"three wishes that others could make next, split by |"`
}

type closeInput struct {
	Comment string `json:"comment" jsonschema:"one short sentence to the author that says why, in their language"`
}

type reportOutput struct {
	Report string `json:"report"`
}

func (v *review) lawTools() *client.Source {
	return client.NewSource("law",
		client.NewTool("test", "Check a law and play it with bots. Reports problems and what became different.", func(ctx context.Context, in testInput) (reportOutput, error) {
			source, err := read(ctx, in.File)
			if err != nil {
				return reportOutput{}, err
			}
			report, err := v.try(ctx, attempt{source, in.Instead})
			return reportOutput{report}, err
		}),
		client.NewTool("merge", "Put a law that passed the test in force, and end the review.", func(ctx context.Context, in mergeInput) (struct{}, error) {
			source, err := read(ctx, in.File)
			if err != nil {
				return struct{}{}, err
			}
			tried := attempt{source, in.Instead}
			if tried != v.passed {
				report, err := v.try(ctx, tried)
				if err != nil {
					return struct{}{}, err
				}
				if tried != v.passed {
					return struct{}{}, fmt.Errorf("not merged, the test failed:\n%s", report)
				}
			}
			v.end(&pull.Verdict{Source: source, Instead: in.Instead, Comment: in.Comment, Ideas: ideasOf(in.Ideas)})
			return struct{}{}, nil
		}),
		client.NewTool("close", "Refuse the request, and end the review.", func(_ context.Context, in closeInput) (struct{}, error) {
			v.end(&pull.Verdict{Comment: in.Comment})
			return struct{}{}, nil
		}),
	)
}

// ideasOf leaves out what is not one.
func ideasOf(text string) []string {
	const most, longest = 3, 80
	var all []string
	for line := range strings.SplitSeq(text, "|") {
		if wish := law.CleanText(line, longest); wish != "" && len(all) < most {
			all = append(all, wish)
		}
	}
	return all
}

func (v *review) end(verdict *pull.Verdict) {
	verdict.Comment = law.CleanText(verdict.Comment, maxComment)
	v.verdict = verdict
	v.done() // whatever the model would still say, nobody reads it
}

func (v *review) try(ctx context.Context, a attempt) (string, error) {
	own := func(l pull.Law) bool { return l.ID == a.instead && l.AuthorID == v.author }
	if a.instead != 0 && !slices.ContainsFunc(v.now.Laws, own) {
		return fmt.Sprintf("FAILED\nproblem: law %d is not in force, or somebody else wrote it. Leave out instead", a.instead), nil
	}
	v.tests++
	v.progress("Testing it on bots")
	for _, look := range picturePattern.FindAllStringSubmatch(a.source, -1) {
		if !v.maintainer.config.Pictures.Has(look[1]) {
			return fmt.Sprintf("FAILED\nproblem: there is no picture %s. Only the pictures tool makes them", look[0]), nil
		}
	}
	c := trial.Case{Law: a.source, Players: v.now.Players}
	for _, l := range v.now.Laws {
		if l.ID != a.instead {
			c.Laws = append(c.Laws, l.Source)
		}
	}
	report, err := v.maintainer.config.Try(ctx, c)
	if err != nil {
		return "", fmt.Errorf("test: %w", err)
	}
	if report.OK() {
		v.passed = a
	}
	return report.String(), nil
}

func read(ctx context.Context, f client.File) (string, error) {
	if f.IsDir() {
		return "", errors.New("that is a directory, not a law")
	}
	from, err := f.Open(ctx)
	if err != nil {
		return "", fmt.Errorf("open the file: %w", err)
	}
	defer from.Close() //nolint:errcheck // only read
	data, err := io.ReadAll(io.LimitReader(from, maxSource))
	if err != nil {
		return "", fmt.Errorf("read the file: %w", err)
	}
	return string(data), nil
}
