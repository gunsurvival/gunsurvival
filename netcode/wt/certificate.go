package wt

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"fmt"
	"math/big"
	"sync"
	"time"
)

// Browsers accept a certificate by its hash alone when it is ECDSA and valid for at most
// two weeks.
const (
	selfSignedValidity = 13 * 24 * time.Hour
	renewBefore        = 3 * 24 * time.Hour
)

// selfSigned makes its own certificates and replaces them before they expire.
type selfSigned struct {
	mu      sync.Mutex
	current *tls.Certificate
	expires time.Time
}

func (s *selfSigned) certificate() (*tls.Certificate, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	if s.current != nil && now.Before(s.expires.Add(-renewBefore)) {
		return s.current, nil
	}
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, fmt.Errorf("generate key: %w", err)
	}
	serial, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 120))
	if err != nil {
		return nil, fmt.Errorf("generate serial number: %w", err)
	}
	template := &x509.Certificate{
		SerialNumber: serial,
		Subject:      pkix.Name{CommonName: "netcode"},
		// Nobody checks the name, but Chrome refuses a certificate without one.
		DNSNames:  []string{"netcode"},
		NotBefore: now.Add(-time.Hour), // clients' clocks differ
		NotAfter:  now.Add(selfSignedValidity),
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		return nil, fmt.Errorf("create certificate: %w", err)
	}
	s.current = &tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}
	s.expires = template.NotAfter
	return s.current, nil
}

// hash is what a client needs to trust the current certificate.
func (s *selfSigned) hash() ([]byte, error) {
	c, err := s.certificate()
	if err != nil {
		return nil, err
	}
	sum := sha256.Sum256(c.Certificate[0])
	return sum[:], nil
}
