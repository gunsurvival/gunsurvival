// Package pictures gets the pictures that laws show: from an address that a player gave,
// from free collections, or drawn by a model. Each becomes a small PNG that this server
// hands out itself, so players' computers never talk to a stranger's.
package pictures

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	_ "image/gif"  // to read them
	_ "image/jpeg" // to read them
	"image/png"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp" // to read them
	"golang.org/x/net/html"
)

const (
	side        = 256 // of what players get, at most
	maxDownload = 12 << 20
	maxPixels   = 30_000_000
	maxKept     = 300
	timeout     = 15 * time.Second
	drawTimeout = 2 * time.Minute
	mostFound   = 6
	// freePictures searches for pictures that anybody may use.
	freePictures = "https://api.openverse.org/v1/images/"
)

// Picture is one that players can see.
type Picture struct {
	// ID is what a look says after "pic:".
	ID            string
	Width, Height int
}

// Painter is an OpenAI-compatible gateway with a model that draws.
type Painter struct{ URL, Key, Model string }

// Store keeps pictures in memory, the newest ones.
type Store struct {
	painter   Painter
	rasterize Rasterizer
	web       *http.Client // for addresses that a stranger chose
	gateway   *http.Client

	mu     sync.Mutex
	images map[string][]byte
	order  []string // oldest first
}

// NewStore is empty.
func NewStore(p Painter, r Rasterizer) *Store {
	return &Store{painter: p, rasterize: r, web: publicOnly(), gateway: &http.Client{Timeout: drawTimeout}, images: map[string][]byte{}}
}

// ServeHTTP answers GET /pictures/<id>.png.
func (s *Store) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	data, ok := s.images[strings.TrimSuffix(r.PathValue("file"), ".png")]
	s.mu.Unlock()
	if !ok {
		http.NotFound(w, r)
		return
	}
	h := w.Header()
	h.Set("Content-Type", "image/png")
	h.Set("Cache-Control", "public, max-age=31536000, immutable")
	h.Set("Access-Control-Allow-Origin", "*")
	h.Set("X-Content-Type-Options", "nosniff")
	_, _ = w.Write(data)
}

// Fetch gets a picture from an address: an image, or a page that names one, as those of
// social networks do.
//
// @param cutout makes a plain background transparent.
func (s *Store) Fetch(ctx context.Context, address string, cutout bool) (Picture, error) {
	data, kind, err := s.get(ctx, address, anyPicture)
	if err != nil {
		return Picture{}, err
	}
	if strings.Contains(kind, "html") {
		found := imageOf(data, address)
		if found == "" {
			return Picture{}, errors.New("that is a page without a picture for others to show. It may need a login: ask for the address of the image itself")
		}
		if data, _, err = s.get(ctx, found, anyPicture); err != nil {
			return Picture{}, err
		}
	}
	return s.keep(data, cutout)
}

// anyPicture asks for an image, or a page about one.
const anyPicture = "image/*,text/html;q=0.8"

func (s *Store) get(ctx context.Context, address, accept string) (data []byte, kind string, err error) {
	u, err := url.Parse(address)
	if err != nil || u.Scheme != "https" && u.Scheme != "http" || u.Host == "" {
		return nil, "", errors.New("that is not an address on the web")
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), http.NoBody)
	if err != nil {
		return nil, "", fmt.Errorf("ask for it: %w", err)
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; link-preview)")
	req.Header.Set("Accept", accept)
	resp, err := s.web.Do(req)
	if err != nil {
		return nil, "", fmt.Errorf("get it: %w", err)
	}
	defer resp.Body.Close() //nolint:errcheck // only read
	if resp.StatusCode != http.StatusOK {
		return nil, "", fmt.Errorf("that address answers %s", resp.Status)
	}
	if data, err = io.ReadAll(io.LimitReader(resp.Body, maxDownload+1)); err != nil {
		return nil, "", fmt.Errorf("get it: %w", err)
	}
	if len(data) > maxDownload {
		return nil, "", errors.New("it is too large")
	}
	return data, http.DetectContentType(data), nil
}

// imageOf finds the picture that a page wants others to show for it.
func imageOf(page []byte, base string) string {
	at, err := url.Parse(base)
	if err != nil {
		return ""
	}
	z := html.NewTokenizer(bytes.NewReader(page))
	for {
		switch z.Next() {
		case html.ErrorToken:
			return ""
		case html.StartTagToken, html.SelfClosingTagToken:
			t := z.Token()
			if t.Data != "meta" {
				continue
			}
			var name, content string
			for _, a := range t.Attr {
				switch a.Key {
				case "property", "name":
					name = a.Val
				case "content":
					content = a.Val
				default:
				}
			}
			if name != "og:image" && name != "twitter:image" && name != "og:image:url" || content == "" {
				continue
			}
			if found, err := at.Parse(content); err == nil {
				return found.String()
			}
		case html.TextToken, html.EndTagToken, html.CommentToken, html.DoctypeToken:
		default:
		}
	}
}

// keep makes a picture small and stores it.
func (s *Store) keep(data []byte, cutout bool) (Picture, error) {
	size, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return Picture{}, errors.New("that is no PNG, JPEG, GIF or WebP")
	}
	if size.Width*size.Height > maxPixels || size.Width == 0 || size.Height == 0 {
		return Picture{}, errors.New("it has too many pixels")
	}
	full, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return Picture{}, fmt.Errorf("the image is broken: %w", err)
	}
	// Larger than it ends up, so that cutting out has clean edges.
	const work = 3 * side
	small := scaled(full, full.Bounds(), work)
	if cutout {
		cutOut(small)
	}
	return s.store(small)
}

// store keeps what is not empty of a picture.
func (s *Store) store(m *image.NRGBA) (Picture, error) {
	small := scaled(m, filled(m), side)
	var to bytes.Buffer
	if err := png.Encode(&to, small); err != nil {
		return Picture{}, fmt.Errorf("write it: %w", err)
	}
	sum := sha256.Sum256(to.Bytes())
	p := Picture{ID: hex.EncodeToString(sum[:8]), Width: small.Bounds().Dx(), Height: small.Bounds().Dy()}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.images[p.ID]; !ok {
		s.order = append(s.order, p.ID)
		s.images[p.ID] = to.Bytes()
	}
	if len(s.order) > maxKept {
		delete(s.images, s.order[0])
		s.order = s.order[1:]
	}
	return p, nil
}

// Has tells whether players can still see that picture.
func (s *Store) Has(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.images[id]
	return ok
}

func scaled(from image.Image, part image.Rectangle, most int) *image.NRGBA {
	w, h := part.Dx(), part.Dy()
	if longest := max(w, h); longest > most {
		w, h = max(1, w*most/longest), max(1, h*most/longest)
	}
	to := image.NewNRGBA(image.Rect(0, 0, w, h))
	draw.CatmullRom.Scale(to, to.Bounds(), from, part, draw.Src, nil)
	return to
}

// filled is the part of a picture that is not transparent.
func filled(m *image.NRGBA) image.Rectangle {
	var part image.Rectangle
	b := m.Bounds()
	const hardly = 12
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if m.NRGBAAt(x, y).A > hardly {
				part = part.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}
	if part.Empty() {
		return b
	}
	return part
}

// cutOut makes everything transparent that has the color of the edge and is connected to it.
// A picture whose corners differ has no plain background, and stays as it is.
func cutOut(m *image.NRGBA) {
	b := m.Bounds()
	w, h := b.Dx(), b.Dy()
	corner := m.NRGBAAt(0, 0)
	if corner.A == 0 {
		return // somebody did it already
	}
	distance := func(x, y int) int {
		c := m.NRGBAAt(x, y)
		return max(apart(c.R, corner.R), apart(c.G, corner.G), apart(c.B, corner.B))
	}
	const same, soft = 24, 60
	if max(distance(w-1, 0), distance(0, h-1), distance(w-1, h-1)) > same {
		return
	}
	seen := make([]bool, w*h)
	var queue []image.Point
	visit := func(x, y int) {
		if x < 0 || y < 0 || x >= w || y >= h || seen[y*w+x] {
			return
		}
		seen[y*w+x] = true
		d := distance(x, y)
		c := m.NRGBAAt(x, y)
		switch {
		case d <= same:
			c.A = 0
			queue = append(queue, image.Pt(x, y))
		case d < soft:
			c.A = uint8(int(c.A) * (d - same) / (soft - same)) //nolint:gosec // smaller than before
		default:
			return
		}
		m.SetNRGBA(x, y, c)
	}
	for x := range w {
		visit(x, 0)
		visit(x, h-1)
	}
	for y := range h {
		visit(0, y)
		visit(w-1, y)
	}
	for len(queue) > 0 {
		p := queue[len(queue)-1]
		queue = queue[:len(queue)-1]
		visit(p.X+1, p.Y)
		visit(p.X-1, p.Y)
		visit(p.X, p.Y+1)
		visit(p.X, p.Y-1)
	}
}

func apart(a, b uint8) int { return max(int(a)-int(b), int(b)-int(a)) }

// Found is a picture that anybody may use.
type Found struct {
	Title   string `json:"title"`
	URL     string `json:"url"`
	License string `json:"license"`
}

// Find looks in free collections.
func (s *Store) Find(ctx context.Context, query string) ([]Found, error) {
	address := freePictures + "?" + url.Values{"q": {query}, "page_size": {strconv.Itoa(mostFound)}, "mature": {"false"}}.Encode()
	data, _, err := s.get(ctx, address, "application/json")
	if err != nil {
		return nil, err
	}
	var answer struct {
		Results []struct {
			Title     string `json:"title"`
			Thumbnail string `json:"thumbnail"`
			License   string `json:"license"`
			Creator   string `json:"creator"`
		} `json:"results"`
	}
	if err = json.Unmarshal(data, &answer); err != nil {
		return nil, fmt.Errorf("read the answer: %w", err)
	}
	found := make([]Found, 0, len(answer.Results))
	for _, r := range answer.Results {
		found = append(found, Found{Title: r.Title, URL: r.Thumbnail, License: r.License + " by " + r.Creator})
	}
	return found, nil
}

// Draw lets the model paint something.
func (s *Store) Draw(ctx context.Context, prompt string) (Picture, error) {
	if s.painter.URL == "" || s.painter.Model == "" {
		return Picture{}, errors.New("nobody can draw here")
	}
	body, err := json.Marshal(map[string]any{
		"model": s.painter.Model, "prompt": prompt, "size": "1024x1024", "quality": "low", "background": "transparent",
	})
	if err != nil {
		return Picture{}, fmt.Errorf("write the request: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimSuffix(s.painter.URL, "/")+"/images/generations", bytes.NewReader(body))
	if err != nil {
		return Picture{}, fmt.Errorf("ask the painter: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+s.painter.Key)
	resp, err := s.gateway.Do(req)
	if err != nil {
		return Picture{}, fmt.Errorf("ask the painter: %w", err)
	}
	defer resp.Body.Close() //nolint:errcheck // only read
	var answer struct {
		Data []struct {
			Image string `json:"b64_json"`
		} `json:"data"`
	}
	const maxAnswer = 40 << 20
	if resp.StatusCode != http.StatusOK {
		return Picture{}, fmt.Errorf("the painter does not work right now (%s): use find, or an emoji", resp.Status)
	}
	if err = json.NewDecoder(io.LimitReader(resp.Body, maxAnswer)).Decode(&answer); err != nil || len(answer.Data) == 0 {
		return Picture{}, errors.New("the painter sent nothing: use find, or an emoji")
	}
	data, err := base64.StdEncoding.DecodeString(answer.Data[0].Image)
	if err != nil {
		return Picture{}, fmt.Errorf("read the painting: %w", err)
	}
	return s.keep(data, false)
}
