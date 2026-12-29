package maintainer

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/den-agent/den/api"
	"github.com/den-agent/den/client"

	"github.com/gunsurvival/gunsurvival/server/internal/pictures"
)

type fetchInput struct {
	URL            string `json:"url"                       jsonschema:"of an image, or of a page such as a post on a social network"`
	KeepBackground bool   `json:"keep_background,omitempty" jsonschema:"a plain background becomes transparent, unless this is true"`
}

type svgInput struct {
	File client.File `json:"file" jsonschema:"an SVG that you wrote, such as /workspace/thing.svg"`
}

type drawInput struct {
	Prompt string `json:"prompt" jsonschema:"what to draw. Say that it is seen from above and lies flat with its front to the left if it is a gun, and that the background is transparent"`
}

type findInput struct {
	Query string `json:"query" jsonschema:"a few English words"`
}

type findOutput struct {
	Pictures []pictures.Found `json:"pictures"`
}

type pictureOutput struct {
	Look   string `json:"look"   jsonschema:"use this as a look in the law"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
}

func (v *review) pictureTools() *client.Source {
	store := v.maintainer.config.Pictures
	return client.NewSource("pictures",
		v.pictureTool(client.NewTool("svg", "Turn an SVG file into a picture. It comes back as a file to look at.", func(ctx context.Context, in svgInput) (pictureOutput, error) {
			v.progress("Drawing")
			source, err := read(ctx, in.File)
			if err != nil {
				return pictureOutput{}, err
			}
			return found(store.Render(ctx, source))
		})),
		v.pictureTool(client.NewTool("fetch", "Get a picture from an address. It comes back as a file to look at.", func(ctx context.Context, in fetchInput) (pictureOutput, error) {
			v.progress("Downloading a picture")
			return found(store.Fetch(ctx, in.URL, !in.KeepBackground))
		})),
		client.NewTool("find", "Search free pictures. Get one of them with fetch.", func(ctx context.Context, in findInput) (findOutput, error) {
			v.progress("Looking for a picture")
			all, err := store.Find(ctx, in.Query)
			if err != nil {
				return findOutput{}, fmt.Errorf("find: %w", err)
			}
			return findOutput{all}, nil
		}),
		v.pictureTool(client.NewTool("draw", "Draw a picture. Takes half a minute, and may not work: then use find or an emoji.", func(ctx context.Context, in drawInput) (pictureOutput, error) {
			v.progress("Drawing a picture")
			return found(store.Draw(ctx, in.Prompt))
		})),
	)
}

func found(p pictures.Picture, err error) (pictureOutput, error) {
	if err != nil {
		return pictureOutput{}, fmt.Errorf("no picture: %w", err)
	}
	return pictureOutput{"pic:" + p.ID, p.Width, p.Height}, nil
}

// pictureTool attaches the picture that a tool returns, for the model to look at.
func (v *review) pictureTool(t client.Tool) client.Tool { //nolint:gocritic // once per turn, and it returns a changed copy
	run := t.Run
	t.Run = func(ctx context.Context, input json.RawMessage) (client.Result, error) {
		result, err := run(ctx, input)
		if err != nil {
			return result, err
		}
		var p pictureOutput
		if err = json.Unmarshal(result.JSON, &p); err != nil {
			return result, fmt.Errorf("read the result: %w", err)
		}
		file := p.Look[len("pic:"):] + ".png"
		result.Attachments = []api.Attachment{{Name: file, URL: v.maintainer.config.PictureURL + file}}
		return result, nil
	}
	return t
}
