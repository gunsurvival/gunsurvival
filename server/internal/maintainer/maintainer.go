// Package maintainer is the agent that reviews pull requests of players: a model in a den
// runtime (https://github.com/den-agent/den), which writes laws in its sandbox and runs the
// tools of this package. den keeps no secret and reaches nothing: pictures and trials
// happen here.
package maintainer

import (
	"context"
	"crypto/rand"
	"encoding/json"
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
	// What one turn may take. Most take 15 seconds, and careful ones two minutes.
	longestQuick   = 2 * time.Minute
	longestCareful = 4 * time.Minute
)

var picturePattern = regexp.MustCompile(`pic:[a-z0-9_]*`)

// Try plays a law somewhere where it can do no harm.
type Try func(ctx context.Context, c trial.Case) (*trial.Report, error)

// Mind is who thinks about a wish, and how much.
type Mind struct {
	// Model at den's gateway, "" for den's default.
	Model string
	// Effort is one of api.Efforts, "" for the default of the model.
	Effort string
}

// Config is what a maintainer needs.
type Config struct {
	// URL of den, such as http://127.0.0.1:8786.
	URL string
	// Quick is for wishes that say what they want, Careful for those that leave much open.
	Quick, Careful Mind
	Try            Try
	Pictures       *pictures.Store
	// PictureURL is where den gets a picture to look at, before "<id>.png".
	PictureURL string
	Log        *slog.Logger
}

// Maintainer is a [pull.Maintainer].
type Maintainer struct {
	config             Config
	den                *client.Client
	quickly, carefully string // instructions
}

// New does not talk to den yet.
func New(c *Config) *Maintainer {
	return &Maintainer{config: *c, den: &client.Client{URL: strings.TrimSuffix(c.URL, "/") + "/invocations", Log: c.Log}, quickly: instructions(quickly), carefully: instructions(carefully)}
}

// Review runs one turn of the agent. It ends as soon as the agent merged or closed.
func (m *Maintainer) Review(ctx context.Context, r *pull.Request, now pull.Situation, progress func(string)) pull.Verdict {
	return m.insist(ctx, r, now, progress, func(v *review) error { return m.turn(ctx, r, now, v) })
}

func (m *Maintainer) insist(ctx context.Context, r *pull.Request, now pull.Situation, progress func(string), turn func(*review) error) pull.Verdict {
	log := m.config.Log.With("pull_request", r.ID)
	began := time.Now()
	var passed attempt
	careful := false
	for i := 0; i < attempts; i++ {
		v := &review{maintainer: m, now: now, author: r.AuthorID, progress: progress, careful: careful}
		err := turn(v)
		if v.ponders {
			careful = true
			i-- // that was no failure, and happens once
			continue
		}
		if v.verdict != nil {
			log.InfoContext(ctx, "reviewed", "text", r.Text, "merged", v.verdict.Source != "", "comment", v.verdict.Comment, "tests", v.tests, "careful", careful, "took", time.Since(began).Round(time.Second))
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
	mind, how, longest := m.config.Quick, m.quickly, longestQuick
	if v.careful {
		mind, how, longest = m.config.Careful, m.carefully, longestCareful
	}
	ctx, cancel := context.WithTimeout(ctx, longest)
	defer cancel()
	request := api.TurnRequest{
		ConversationID: rand.Text() + rand.Text(), TurnID: rand.Text(), Instructions: how,
		History: []agent.Message{{Role: agent.RoleUser, Context: contextOf(now), Content: wishOf(r)}},
		Model:   mind.Model, Vision: mind.Model != "", Effort: mind.Effort,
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

	careful bool
	ponders bool // it wants more time
	tests   int
	passed  attempt // that passed last
	verdict *pull.Verdict
}

// attempt is a law that could come into force.
type attempt struct {
	source  string
	instead uint32
}

type testInput struct {
	File    client.File `json:"file"              jsonschema:"the law, such as /workspace/law.star"`
	Instead uint32      `json:"instead,omitempty" jsonschema:"as in merge"`
}

type reportOutput struct {
	Report string `json:"report"`
}

type mergeInput struct {
	File    client.File `json:"file"              jsonschema:"the law, such as /workspace/law.star"`
	Instead uint32      `json:"instead,omitempty" jsonschema:"the number of a law in force by the same author that this one replaces. Leave it out for a law on top of the others"`
	Comment string      `json:"comment"           jsonschema:"one short sentence to the author, in their language"`
	Ideas   string      `json:"ideas"             jsonschema:"three wishes that others could make next, split by |"`
}

type closeInput struct {
	Comment string `json:"comment" jsonschema:"one short sentence to the author that says why, in their language"`
}

func (v *review) lawTools() *client.Source {
	other := client.NewTool("ponder", "Get the wish again, with more time and the means to try a law out.", func(context.Context, struct{}) (struct{}, error) {
		v.progress("Taking its time for this one")
		v.ponders = true
		v.done()
		return struct{}{}, nil
	})
	if v.careful {
		other = v.testTool()
	}
	return client.NewSource("law", other,
		client.NewTool("merge", "Play a law with bots. If it passes, it is in force and the review ends. If not, it says why.", func(ctx context.Context, in mergeInput) (struct{}, error) {
			source, _, err := v.drawn(ctx, in.File)
			if err != nil {
				return struct{}{}, err
			}
			if (attempt{source, in.Instead}) != v.passed {
				if _, err = v.try(ctx, source, in.Instead); err != nil {
					return struct{}{}, err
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

// testTool also shows the pictures of the law.
func (v *review) testTool() client.Tool {
	var drawings []pictures.Picture
	t := client.NewTool("test", "Check a law and play it with bots. Reports what became different, and shows its pictures.", func(ctx context.Context, in testInput) (reportOutput, error) {
		source, drawn, err := v.drawn(ctx, in.File)
		drawings = drawn
		if err != nil {
			return reportOutput{}, err
		}
		report, err := v.try(ctx, source, in.Instead)
		return reportOutput{report}, err
	})
	run := t.Run
	t.Run = func(ctx context.Context, input json.RawMessage) (client.Result, error) {
		drawings = nil
		result, err := run(ctx, input)
		for _, p := range drawings {
			result.Attachments = append(result.Attachments, v.maintainer.attachment(p.ID))
		}
		return result, err
	}
	return t
}

func (v *review) drawn(ctx context.Context, f client.File) (source string, all []pictures.Picture, err error) {
	source, err = read(ctx, f)
	if err != nil {
		return "", nil, err
	}
	return v.draw(ctx, source)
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

// What a drawing in a law leaves out, because it is the same in all of them.
const canvas = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 200 200" fill="none" stroke="#20262b" stroke-width="10" stroke-linejoin="round" stroke-linecap="round">%s</svg>`

// draw makes pictures of the drawings in a law, and names those in it instead.
func (v *review) draw(ctx context.Context, source string) (drawn string, all []pictures.Picture, err error) {
	source, drawings, err := law.CutDrawings(source)
	if err != nil {
		return "", nil, fmt.Errorf("not merged: %w", err)
	}
	if len(drawings) > 0 {
		v.progress("Drawing")
	}
	looks := map[string]string{}
	for name, shapes := range drawings {
		picture, err := v.maintainer.config.Pictures.Render(ctx, fmt.Sprintf(canvas, shapes))
		if err != nil {
			return "", nil, fmt.Errorf("not merged, the picture %s: %w", name, err)
		}
		looks[name] = picture.ID
		all = append(all, picture)
	}
	unknown := ""
	source = picturePattern.ReplaceAllStringFunc(source, func(look string) string {
		name := strings.TrimPrefix(look, "pic:")
		if id, ok := looks[name]; ok {
			return "pic:" + id
		}
		if !v.maintainer.config.Pictures.Has(name) {
			unknown = look
		}
		return look
	})
	if unknown != "" {
		return "", nil, fmt.Errorf("not merged: there is no picture %s", unknown)
	}
	return source, all, nil
}

// try fails if a law must not come into force.
func (v *review) try(ctx context.Context, source string, instead uint32) (report string, err error) {
	own := func(l pull.Law) bool { return l.ID == instead && l.AuthorID == v.author }
	if instead != 0 && !slices.ContainsFunc(v.now.Laws, own) {
		return "", fmt.Errorf("not merged: law %d is not in force, or somebody else wrote it. Leave out instead", instead)
	}
	v.tests++
	v.progress("Testing it on bots")
	c := trial.Case{Law: source, Players: v.now.Players}
	for _, l := range v.now.Laws {
		if l.ID != instead {
			c.Laws = append(c.Laws, l.Source)
		}
	}
	played, err := v.maintainer.config.Try(ctx, c)
	if err != nil {
		return "", fmt.Errorf("test: %w", err)
	}
	if !played.OK() {
		return "", fmt.Errorf("not merged, the test failed:\n%s", played)
	}
	v.passed = attempt{source, instead}
	return played.String(), nil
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
