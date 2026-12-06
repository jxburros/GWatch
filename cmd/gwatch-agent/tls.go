package main

import (
	"crypto/sha256"
	"crypto/subtle"
	"crypto/tls"
	"encoding/hex"
	"fmt"
	"sync"
)

// firstUseTrust is what --insecure means when no key is pinned yet: the
// certificate the server shows on the first connection is accepted, and every
// connection after it must show the same key. Pairing keeps that key in
// agent.json straight away (pair); an agent enrolled with a token keeps it
// after its first accepted request (keepFirstUsePin). Until then the key is
// held here, so one run of the agent never accepts two different keys (#295).
type firstUseTrust struct {
	mu  sync.Mutex
	pin string
}

// seen is the key the first connection showed, or "" before any connection.
func (f *firstUseTrust) seen() string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.pin
}

func (f *firstUseTrust) tlsConfig() *tls.Config {
	return &tls.Config{InsecureSkipVerify: true, MinVersion: tls.VersionTLS12, VerifyConnection: func(cs tls.ConnectionState) error {
		if len(cs.PeerCertificates) == 0 {
			return fmt.Errorf("server did not present a certificate")
		}
		got := spkiPin(cs)
		f.mu.Lock()
		defer f.mu.Unlock()
		if f.pin == "" {
			f.pin = got
			return nil
		}
		if subtle.ConstantTimeCompare([]byte(got), []byte(f.pin)) != 1 {
			return fmt.Errorf("server certificate key changed since this agent first connected; restart the agent after verifying the server's identity")
		}
		return nil
	}}
}

// spkiPin is the SHA-256 of the server certificate's public key, in hex: the
// form certPin takes in agent.json.
func spkiPin(cs tls.ConnectionState) string {
	sum := sha256.Sum256(cs.PeerCertificates[0].RawSubjectPublicKeyInfo)
	return hex.EncodeToString(sum[:])
}
func pinnedTLS(pin string) *tls.Config {
	return &tls.Config{InsecureSkipVerify: true, MinVersion: tls.VersionTLS12, VerifyConnection: func(cs tls.ConnectionState) error {
		if len(cs.PeerCertificates) == 0 {
			return fmt.Errorf("server did not present a certificate")
		}
		sum := sha256.Sum256(cs.PeerCertificates[0].RawSubjectPublicKeyInfo)
		if subtle.ConstantTimeCompare([]byte(hex.EncodeToString(sum[:])), []byte(pin)) != 1 {
			return fmt.Errorf("server certificate key changed; pair again after verifying its identity")
		}
		return nil
	}}
}
