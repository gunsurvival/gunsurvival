package wt

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/quic-go/quic-go"
	"github.com/quic-go/quic-go/http3"
	"github.com/quic-go/webtransport-go"

	"github.com/gunsurvival/gunsurvival/netcode"
	"github.com/gunsurvival/gunsurvival/netcode/internal/nettest"
)

func start(ctx context.Context, t *testing.T, r *netcode.Room) *Server {
	t.Helper()
	s, err := Listen(ctx, "127.0.0.1:0", nil, r, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}
	stopped := make(chan error)
	ctx, cancel := context.WithCancel(ctx)
	go func() { stopped <- s.Serve(ctx) }()
	t.Cleanup(func() {
		cancel()
		if err := <-stopped; err != nil {
			t.Error(err)
		}
	})
	return s
}

// dial connects like a browser: by what Info says, trusting only the certificate it names.
func dial(ctx context.Context, t *testing.T, s *Server, origin string) (*webtransport.Session, error) {
	t.Helper()
	w := httptest.NewRecorder()
	s.Info().ServeHTTP(w, httptest.NewRequestWithContext(ctx, http.MethodGet, "/", http.NoBody))
	var info struct {
		Port int    `json:"port"`
		Path string `json:"path"`
		Hash []byte `json:"certificate_hash"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &info); err != nil {
		t.Fatal(err)
	}
	d := webtransport.Transport{
		TLSClientConfig: &tls.Config{
			InsecureSkipVerify: true, // VerifyPeerCertificate does it, by the hash
			NextProtos:         []string{http3.NextProtoH3},
			VerifyPeerCertificate: func(raw [][]byte, _ [][]*x509.Certificate) error {
				if sum := sha256.Sum256(raw[0]); !bytes.Equal(sum[:], info.Hash) {
					return errors.New("another certificate")
				}
				return nil
			},
		},
		QUICConfig: &quic.Config{EnableDatagrams: true, EnableStreamResetPartialDelivery: true},
	}
	t.Cleanup(func() { d.Close() })
	_, session, err := d.Dial(ctx, fmt.Sprintf("https://127.0.0.1:%d%s", info.Port, info.Path), http.Header{"Origin": {origin}}) //nolint:bodyclose // the session is the body
	return session, err
}

func TestSession(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	g := nettest.NewGame()
	session, err := dial(ctx, t, start(ctx, t, g.Room), "http://127.0.0.1:5173")
	if err != nil {
		t.Fatal(err)
	}
	stream, err := session.AcceptStream(ctx)
	if err != nil {
		t.Fatal(err)
	}
	c := &conn{session: session, stream: stream, frames: make(chan netcode.Frame), failed: make(chan error, 2)}
	go c.readMessages(ctx)
	go c.readPackets(ctx)
	go func() { // only clients get packets as streams
		for {
			large, err := session.AcceptUniStream(ctx)
			if err != nil {
				return
			}
			if data, err := io.ReadAll(large); err == nil {
				c.pass(ctx, netcode.Frame{Packet: true, Data: data})
			}
		}
	}()
	g.Play(ctx, t, c, func() { session.CloseWithError(0, "") })
}

func TestOtherOriginIsRefused(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	if _, err := dial(ctx, t, start(ctx, t, nettest.NewGame().Room), "https://evil.example"); err == nil {
		t.Fatal("a page from another host got in")
	}
}

func TestCertificateIsRenewedInTime(t *testing.T) {
	t.Parallel()
	var s selfSigned
	first, err := s.certificate()
	if err != nil {
		t.Fatal(err)
	}
	if again, _ := s.certificate(); again != first {
		t.Fatal("a new certificate for every connection")
	}
	s.expires = time.Now().Add(renewBefore - time.Minute)
	if next, _ := s.certificate(); next == first {
		t.Fatal("kept a certificate that is about to expire")
	}
}
