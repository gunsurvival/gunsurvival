// Package wt connects players over WebTransport (HTTP/3 on QUIC). Packets travel as
// datagrams: a lost one delays nothing.
package wt

import (
	"context"
	"crypto/tls"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"time"

	"github.com/quic-go/quic-go"
	"github.com/quic-go/quic-go/http3"
	"github.com/quic-go/webtransport-go"

	"github.com/gunsurvival/gunsurvival/netcode"
)

const (
	path         = "/netcode"
	writeTimeout = 5 * time.Second
	keepAlive    = 5 * time.Second
	idleTimeout  = 15 * time.Second
	lengthBytes  = 4
)

// Server accepts players over QUIC, on a UDP port of its own.
type Server struct {
	server     *webtransport.Server
	udp        net.PacketConn
	selfSigned *selfSigned // nil when the caller has a certificate
}

// Listen opens the UDP address and seats each connection in r. Without a certificate it
// makes its own, which clients trust by the hash that [Server.Info] tells them.
// Pages from other hosts are refused.
func Listen(ctx context.Context, addr string, certificate *tls.Certificate, r *netcode.Room, log *slog.Logger) (*Server, error) {
	udp, err := new(net.ListenConfig).ListenPacket(ctx, "udp", addr)
	if err != nil {
		return nil, fmt.Errorf("listen for QUIC: %w", err)
	}
	s := &Server{udp: udp}
	config := &tls.Config{MinVersion: tls.VersionTLS13}
	if certificate != nil {
		config.Certificates = []tls.Certificate{*certificate}
	} else {
		s.selfSigned = &selfSigned{}
		config.GetCertificate = func(*tls.ClientHelloInfo) (*tls.Certificate, error) { return s.selfSigned.certificate() }
	}

	mux := http.NewServeMux()
	h3 := &http3.Server{
		Handler:   mux,
		TLSConfig: http3.ConfigureTLSConfig(config),
		QUICConfig: &quic.Config{
			EnableDatagrams: true, EnableStreamResetPartialDelivery: true,
			KeepAlivePeriod: keepAlive, MaxIdleTimeout: idleTimeout,
		},
	}
	webtransport.ConfigureHTTP3Server(h3)
	s.server = &webtransport.Server{H3: h3, CheckOrigin: sameHost}
	mux.HandleFunc(path, func(w http.ResponseWriter, req *http.Request) {
		session, err := s.server.Upgrade(w, req)
		if err != nil {
			log.WarnContext(req.Context(), "webtransport refused", "err", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		serve(session, r, req.URL.Query().Get(netcode.TicketParameter), log.With("transport", "webtransport"))
	})
	return s, nil
}

// Serve accepts players until ctx is done.
func (s *Server) Serve(ctx context.Context) error {
	stop := context.AfterFunc(ctx, func() { _ = s.server.Close() })
	defer stop()
	defer func() { _ = s.udp.Close() }()
	if err := s.server.Serve(s.udp); err != nil && ctx.Err() == nil {
		return fmt.Errorf("serve QUIC: %w", err)
	}
	return nil
}

// Info tells clients how to connect. Serve it from the page's own origin.
func (s *Server) Info() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		info := struct {
			Port            int    `json:"port"`
			Path            string `json:"path"`
			CertificateHash []byte `json:"certificate_hash,omitempty"`
		}{Path: path}
		if addr, ok := s.udp.LocalAddr().(*net.UDPAddr); ok {
			info.Port = addr.Port
		}
		if s.selfSigned != nil {
			hash, err := s.selfSigned.hash()
			if err != nil {
				http.Error(w, "no certificate", http.StatusInternalServerError)
				return
			}
			info.CertificateHash = hash
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		_ = json.NewEncoder(w).Encode(info) // the client is gone if this fails
	})
}

// sameHost compares without the port: the page comes from another one.
func sameHost(req *http.Request) bool {
	origin, err := url.Parse(req.Header.Get("Origin"))
	if err != nil {
		return false
	}
	host := (&url.URL{Host: req.Host}).Hostname()
	return origin.Hostname() == host
}

func serve(session *webtransport.Session, r *netcode.Room, ticket string, log *slog.Logger) {
	ctx := session.Context()
	defer func() { _ = session.CloseWithError(0, "") }()
	stream, err := session.OpenStreamSync(ctx)
	if err != nil {
		log.WarnContext(ctx, "cannot open the message stream", "err", err)
		return
	}
	c := &conn{session: session, stream: stream, frames: make(chan netcode.Frame), failed: make(chan error, 2)}
	go c.readMessages(ctx)
	go c.readPackets(ctx)
	netcode.Serve(ctx, c, r, ticket, log)
}

// conn sends messages on one stream, each after its length, and packets as datagrams.
type conn struct {
	session *webtransport.Session
	stream  *webtransport.Stream
	frames  chan netcode.Frame
	failed  chan error
}

func (c *conn) Read(ctx context.Context) (netcode.Frame, error) {
	select {
	case f := <-c.frames:
		return f, nil
	case err := <-c.failed:
		return netcode.Frame{}, err
	case <-ctx.Done():
		return netcode.Frame{}, fmt.Errorf("read: %w", ctx.Err())
	}
}

func (c *conn) readMessages(ctx context.Context) {
	for {
		var length [lengthBytes]byte
		if _, err := io.ReadFull(c.stream, length[:]); err != nil {
			c.failed <- fmt.Errorf("read message: %w", err)
			return
		}
		n := binary.LittleEndian.Uint32(length[:])
		if n > netcode.MaxMessageBytes {
			c.failed <- errors.New("message is too long")
			return
		}
		data := make([]byte, n)
		if _, err := io.ReadFull(c.stream, data); err != nil {
			c.failed <- fmt.Errorf("read message: %w", err)
			return
		}
		c.pass(ctx, netcode.Frame{Data: data})
	}
}

func (c *conn) readPackets(ctx context.Context) {
	for {
		data, err := c.session.ReceiveDatagram(ctx)
		if err != nil {
			c.failed <- fmt.Errorf("read packet: %w", err)
			return
		}
		c.pass(ctx, netcode.Frame{Packet: true, Data: data})
	}
}

func (c *conn) pass(ctx context.Context, f netcode.Frame) {
	select {
	case c.frames <- f:
	case <-ctx.Done():
	}
}

func (c *conn) SendMessage(_ context.Context, data []byte) error {
	if err := c.stream.SetWriteDeadline(time.Now().Add(writeTimeout)); err != nil {
		return fmt.Errorf("write message: %w", err)
	}
	frame := binary.LittleEndian.AppendUint32(make([]byte, 0, lengthBytes+len(data)), uint32(len(data))) //nolint:gosec // never 4 GB
	if _, err := c.stream.Write(append(frame, data...)); err != nil {
		return fmt.Errorf("write message: %w", err)
	}
	return nil
}

// SendPacket gives a packet that is too large for a datagram a stream of its own, so it
// still holds up no other.
func (c *conn) SendPacket(ctx context.Context, data []byte) error {
	err := c.session.SendDatagram(data)
	if err == nil {
		return nil
	}
	if tooLarge := new(quic.DatagramTooLargeError); !errors.As(err, &tooLarge) {
		return fmt.Errorf("write packet: %w", err)
	}
	ctx, cancel := context.WithTimeout(ctx, writeTimeout)
	defer cancel()
	stream, err := c.session.OpenUniStreamSync(ctx)
	if err != nil {
		return fmt.Errorf("open stream for a large packet: %w", err)
	}
	if _, err := stream.Write(data); err != nil {
		return fmt.Errorf("write large packet: %w", err)
	}
	if err := stream.Close(); err != nil {
		return fmt.Errorf("finish large packet: %w", err)
	}
	return nil
}
