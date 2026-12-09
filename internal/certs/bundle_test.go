package certs

import (
	"bytes"
	"crypto/x509"
	"encoding/pem"
	"testing"
)

func TestBundle(t *testing.T) {
	ca, err := create(t.TempDir(), "test")
	if err != nil {
		t.Fatal(err)
	}
	old := SystemRoots
	t.Cleanup(func() { SystemRoots = old })

	// Every block parses, and Mozilla's list alone has no extras section.
	SystemRoots = func() [][]byte { return nil }
	base := Bundle()
	n := 0
	for rest := base; ; {
		var b *pem.Block
		if b, rest = pem.Decode(rest); b == nil {
			break
		}
		if _, err := x509.ParseCertificate(b.Bytes); err != nil {
			t.Fatalf("certificate %d: %v", n, err)
		}
		n++
	}
	if n < 100 || bytes.Contains(base, []byte("Trusted by Windows")) {
		t.Errorf("%d certificates; extras section: %v", n, bytes.Contains(base, []byte("Trusted by Windows")))
	}

	// A root Windows trusts is added once, even when listed twice; one
	// already in Mozilla's list isn't repeated.
	mozilla, _ := pem.Decode(mozillaPEM)
	SystemRoots = func() [][]byte { return [][]byte{ca.Cert.Raw, mozilla.Bytes, ca.Cert.Raw} }
	got := Bundle()
	own := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: ca.Cert.Raw})
	if bytes.Count(got, own) != 1 {
		t.Errorf("kiln's CA appears %d times", bytes.Count(got, own))
	}
	if c := bytes.Count(got, []byte("BEGIN CERTIFICATE")); c != n+1 {
		t.Errorf("got %d certificates, want %d", c, n+1)
	}
	if !bytes.Equal(got, Bundle()) {
		t.Error("not deterministic")
	}
}
