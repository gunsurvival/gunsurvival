package pictures

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"
)

func painted(t *testing.T, w, h int, dot image.Rectangle) []byte {
	t.Helper()
	m := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			m.Set(x, y, color.White)
			if image.Pt(x, y).In(dot) {
				m.Set(x, y, color.NRGBA{200, 0, 0, 255})
			}
		}
	}
	var to bytes.Buffer
	if err := png.Encode(&to, m); err != nil {
		t.Fatal(err)
	}
	return to.Bytes()
}

func TestKeepsASmallCutOut(t *testing.T) {
	t.Parallel()
	s := NewStore(Painter{}, Rasterize)
	p, err := s.keep(painted(t, 1200, 600, image.Rect(200, 100, 1000, 500)), true)
	if err != nil {
		t.Fatal(err)
	}
	if p.Width != side || p.Height > side*6/10 || p.Height < side*4/10 || !s.Has(p.ID) {
		t.Fatalf("%+v", p)
	}
	mux := http.NewServeMux()
	mux.Handle("GET /pictures/{file}", s)
	for path, want := range map[string]int{"/pictures/" + p.ID + ".png": 200, "/pictures/0123456789abcdef.png": 404} {
		answer := httptest.NewRecorder()
		mux.ServeHTTP(answer, httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, http.NoBody))
		if answer.Code != want {
			t.Errorf("%s: %d", path, answer.Code)
		}
	}
	if _, err = s.keep([]byte("<svg/>"), false); err == nil {
		t.Error("took something that is no picture")
	}
}

func TestStrangersReachOnlyThePublicInternet(t *testing.T) {
	t.Parallel()
	inside := httptest.NewServer(http.NotFoundHandler())
	defer inside.Close()
	s := NewStore(Painter{}, Rasterize)
	for _, address := range []string{
		inside.URL, "http://localhost/", "http://169.254.169.254/latest/meta-data", "http://[::1]/", "http://192.168.1.1/", "file:///etc/passwd", "https://example.com:22/", "nonsense",
	} {
		if _, err := s.Fetch(t.Context(), address, false); err == nil || strings.Contains(err.Error(), "404") {
			t.Errorf("%s: %v", address, err)
		}
	}
	for address, want := range map[string]bool{
		"1.1.1.1": true, "2606:4700::1111": true, "10.0.0.1": false, "::ffff:127.0.0.1": false, "100.64.0.1": false, "fe80::1": false, "64:ff9b::7f00:1": false, "fd00::1": false,
	} {
		if public(netip.MustParseAddr(address)) != want {
			t.Errorf("public(%s) is not %v", address, want)
		}
	}
}

func TestFindsThePictureOfAPage(t *testing.T) {
	t.Parallel()
	page := `<html><head><meta charset="utf-8"><meta property="og:image" content="/a.jpg?x=1&amp;y=2"></head>`
	if got := imageOf([]byte(page), "https://example.com/post/1"); got != "https://example.com/a.jpg?x=1&y=2" {
		t.Fatal(got)
	}
}
