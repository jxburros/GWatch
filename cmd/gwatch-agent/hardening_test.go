package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/hex"
	"encoding/json"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestServiceControlsNeedNoCredentials(t *testing.T) {
	for _, cmd := range []string{"status", "uninstall", "start", "stop", "restart"} {
		if err := (config{}).validate(cmd); err != nil {
			t.Errorf("%s: %v", cmd, err)
		}
	}
}
func TestServeRejectsEmptyAndLimitsGuesses(t *testing.T) {
	for _, token := range []string{"", "separate-serve-secret"} {
		handler := (&program{cfg: config{token: token}}).metricsHandler()
		for i := 0; i < 12; i++ {
			r := httptest.NewRequest("GET", "/metrics", nil)
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, r)
			want := http.StatusUnauthorized
			if i >= 10 {
				want = http.StatusTooManyRequests
			}
			if w.Code != want {
				t.Fatalf("attempt %d: %d, want %d", i, w.Code, want)
			}
		}
	}
}
func TestPinnedTLSRejectsChangedServerKey(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) }))
	defer server.Close()
	sum := sha256.Sum256(server.Certificate().RawSubjectPublicKeyInfo)
	client := newClient(config{certPin: hex.EncodeToString(sum[:])})
	resp, err := client.Get(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	client = newClient(config{certPin: "0000000000000000000000000000000000000000000000000000000000000000"})
	if resp, err = client.Get(server.URL); err == nil {
		resp.Body.Close()
		t.Fatal("changed pin accepted")
	}
}

func TestServeLockoutAppliesBeforeSecretComparison(t *testing.T) {
	l := newServeLimiter()
	now := time.Now()
	want := []byte("secret")
	for i := 0; i < 10; i++ {
		if status := l.authenticate("192.0.2.1:1234", []byte("wrong"), want, now); status != 401 {
			t.Fatal(status)
		}
	}
	if status := l.authenticate("192.0.2.1:1234", want, want, now); status != 429 {
		t.Fatal("correct guess bypassed lockout")
	}
	if status := l.authenticate("192.0.2.2:1234", want, want, now); status != 0 {
		t.Fatal("unrelated peer blocked")
	}
	if status := l.authenticate("192.0.2.1:1234", want, want, now.Add(time.Minute)); status != 0 {
		t.Fatal("lockout did not expire")
	}
}

// An agent enrolled with a token and --insecure used to skip verification for
// the life of the install (#295). It now holds the server to the key it showed
// first, and keeps that key in agent.json once a request has been accepted.
func TestInsecureWithoutPinTrustsFirstKeyOnly(t *testing.T) {
	ok := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) })
	first := httptest.NewTLSServer(ok)
	defer first.Close()
	// httptest gives every server the same certificate; a different key needs
	// a certificate of its own.
	second := httptest.NewUnstartedServer(ok)
	second.TLS = &tls.Config{Certificates: []tls.Certificate{otherCertificate(t)}}
	second.StartTLS()
	defer second.Close()

	path := filepath.Join(t.TempDir(), "agent.json")
	if err := os.WriteFile(path, []byte(`{"server":"`+first.URL+`","token":"gwa_x","insecure":true}`), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg := config{server: first.URL, insecure: true, configPath: path}
	client, trust := newTrustingClient(cfg)
	if trust == nil {
		t.Fatal("--insecure with no pin gave no first-use trust")
	}
	if keepFirstUsePin(cfg, trust) {
		t.Fatal("a pin was kept before any connection")
	}
	resp, err := client.Get(first.URL)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	client.CloseIdleConnections()
	if resp, err = client.Get(second.URL); err == nil {
		resp.Body.Close()
		t.Fatal("a second, different server key was accepted in the same run")
	}

	if !keepFirstUsePin(cfg, trust) {
		t.Fatal("the pin was not kept")
	}
	sum := sha256.Sum256(first.Certificate().RawSubjectPublicKeyInfo)
	want := hex.EncodeToString(sum[:])
	var saved struct {
		CertPin  string `json:"certPin"`
		Insecure bool   `json:"insecure"`
		Token    string `json:"token"`
	}
	raw, _ := os.ReadFile(path)
	if err := json.Unmarshal(raw, &saved); err != nil {
		t.Fatal(err)
	}
	if saved.CertPin != want || saved.Insecure || saved.Token != "gwa_x" {
		t.Fatalf("agent.json holds certPin %q insecure %v token %q; want the first server's pin, insecure off and the token untouched", saved.CertPin, saved.Insecure, saved.Token)
	}
	// A pinned or verifying client has nothing to keep.
	if _, tr := newTrustingClient(config{certPin: want, insecure: true}); tr != nil {
		t.Fatal("a pinned client still carries first-use trust")
	}
	if _, tr := newTrustingClient(config{}); tr != nil {
		t.Fatal("a verifying client carries first-use trust")
	}
}

func otherCertificate(t *testing.T) tls.Certificate {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{SerialNumber: big.NewInt(2), NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour), IPAddresses: []net.IP{net.ParseIP("127.0.0.1")}}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}
}
