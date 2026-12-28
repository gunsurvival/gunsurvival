package pictures

import (
	"errors"
	"fmt"
	"image"
	"regexp"
	"strings"

	"github.com/srwiley/oksvg"
	"github.com/srwiley/rasterx"
)

const maxVector = 24 << 10

// endless is what would keep the painter busy for a very long time.
var (
	endless = regexp.MustCompile(`dasharray|\d{6}|\d[eE]\+?\d`)
	colors  = regexp.MustCompile(`#[0-9a-fA-F]+`)
)

// Render paints an SVG that somebody wrote: shapes, paths and gradients, but no text, styles
// or other pictures.
func (s *Store) Render(source string) (p Picture, err error) {
	if len(source) > maxVector {
		return Picture{}, fmt.Errorf("the SVG has %d bytes, at most %d are allowed", len(source), maxVector)
	}
	if found := endless.FindString(colors.ReplaceAllString(source, "#")); found != "" {
		return Picture{}, fmt.Errorf("the SVG has %q: no dashes, and no numbers of a million or more", found)
	}
	defer func() { // the parser trusts what it reads
		if broken := recover(); broken != nil {
			err = fmt.Errorf("the SVG is broken: %v", broken)
		}
	}()
	icon, err := oksvg.ReadIconStream(strings.NewReader(source), oksvg.StrictErrorMode)
	if err != nil {
		return Picture{}, fmt.Errorf("the SVG is broken: %w", err)
	}
	w, h := icon.ViewBox.W, icon.ViewBox.H
	if !(w > 0 && h > 0) {
		return Picture{}, errors.New("the SVG needs a viewBox")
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
	m := scaled(canvas, canvas.Bounds(), work)
	if part := filled(m); part == m.Bounds() && m.NRGBAAt(wide/2, high/2).A == 0 {
		return Picture{}, errors.New("the SVG is empty")
	}
	return s.store(m)
}
