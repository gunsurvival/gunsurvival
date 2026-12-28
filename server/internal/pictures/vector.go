package pictures

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/png"
	"regexp"
	"slices"
	"strings"

	"github.com/srwiley/oksvg"
	"github.com/srwiley/rasterx"
)

const maxVector = 24 << 10

// Colors look like numbers to these two, so they go first.
var (
	colors = regexp.MustCompile(`#[0-9a-fA-F]+`)
	dashes = regexp.MustCompile(`dasharray`)
	huge   = regexp.MustCompile(`\d{6}|[\d.][eE]\+?\d`)
)

// Rasterizer turns an SVG into a PNG. [Rasterize] does, but a hostile drawing can keep it busy
// for hours or eat all memory, so a server gives it a process that it can kill.
type Rasterizer func(ctx context.Context, source string) ([]byte, error)

// Render makes a picture of an SVG that somebody wrote.
func (s *Store) Render(ctx context.Context, source string) (Picture, error) {
	if len(source) > maxVector {
		return Picture{}, fmt.Errorf("the SVG has %d bytes, at most %d are allowed", len(source), maxVector)
	}
	data, err := s.rasterize(ctx, source)
	if err != nil {
		return Picture{}, err
	}
	return s.keep(data, false)
}

// Rasterize knows shapes, paths and gradients, but no text, styles or other pictures.
func Rasterize(_ context.Context, source string) (data []byte, err error) {
	plain := colors.ReplaceAllString(source, "#")
	if dashes.MatchString(plain) {
		return nil, errors.New("the SVG has dashes, which are not allowed")
	}
	if found := huge.FindString(plain); found != "" {
		return nil, fmt.Errorf("the SVG has %q: at most five digits in a row, and no exponents", found)
	}
	defer func() { // the parser trusts what it reads
		if broken := recover(); broken != nil {
			err = fmt.Errorf("the SVG is broken: %v", broken)
		}
	}()
	icon, err := oksvg.ReadIconStream(strings.NewReader(source), oksvg.StrictErrorMode)
	if err != nil {
		return nil, fmt.Errorf("the SVG is broken: %w", err)
	}
	w, h := icon.ViewBox.W, icon.ViewBox.H
	if !(w > 0 && h > 0) {
		return nil, errors.New("the SVG needs a viewBox")
	}
	const work = 2 * side
	scale := work / max(w, h)
	wide, high := max(1, int(w*scale)), max(1, int(h*scale))
	icon.SetTarget(0, 0, float64(wide), float64(high))
	for i := range icon.SVGPaths { // SetTarget only moves the points
		icon.SVGPaths[i].LineWidth *= scale
	}
	canvas := image.NewRGBA(image.Rect(0, 0, wide, high))
	icon.Draw(rasterx.NewDasher(wide, high, rasterx.NewScannerGV(wide, high, canvas, canvas.Bounds())), 1)
	if !slices.ContainsFunc(canvas.Pix, func(part uint8) bool { return part != 0 }) {
		return nil, errors.New("the SVG is empty")
	}
	var to bytes.Buffer
	if err = png.Encode(&to, canvas); err != nil {
		return nil, fmt.Errorf("write it: %w", err)
	}
	return to.Bytes(), nil
}
