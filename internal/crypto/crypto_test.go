package crypto

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

// mustKeyPair is a test helper: it fails the test immediately if key
// generation fails, so individual tests stay short.
func mustKeyPair(t *testing.T) *KeyPair {
	t.Helper()
	kp, err := GenerateKeyPair()
	if err != nil {
		t.Fatalf("GenerateKeyPair: %v", err)
	}
	return kp
}

func TestEncryptDecryptRoundTrip(t *testing.T) {
	alice := mustKeyPair(t)
	bob := mustKeyPair(t)
	msg := []byte("hello bob")

	ciphertext, err := alice.Encrypt(msg, bob.PublicKey())
	if err != nil {
		t.Fatalf("Encrypt: %v", err)
	}

	got, err := bob.Decrypt(ciphertext, alice.PublicKey())
	if err != nil {
		t.Fatalf("Decrypt: %v", err)
	}
	if !bytes.Equal(got, msg) {
		t.Errorf("Decrypt = %q, want %q", got, msg)
	}
}

func TestEncryptUsesFreshNonce(t *testing.T) {
	alice := mustKeyPair(t)
	bob := mustKeyPair(t)
	msg := []byte("same message")

	c1, _ := alice.Encrypt(msg, bob.PublicKey())
	c2, _ := alice.Encrypt(msg, bob.PublicKey())
	if bytes.Equal(c1, c2) {
		t.Error("encrypting the same message twice produced identical ciphertext; nonce is being reused")
	}
}

func TestDecryptRejectsBadInput(t *testing.T) {
	alice := mustKeyPair(t)
	bob := mustKeyPair(t)
	eve := mustKeyPair(t)

	ciphertext, err := alice.Encrypt([]byte("secret"), bob.PublicKey())
	if err != nil {
		t.Fatalf("Encrypt: %v", err)
	}

	tampered := bytes.Clone(ciphertext)
	tampered[len(tampered)-1] ^= 0xFF

	// Table-driven test: each case is one row, run as a named subtest.
	tests := []struct {
		name       string
		receiver   *KeyPair
		ciphertext []byte
		senderKey  []byte
	}{
		{"wrong receiver", eve, ciphertext, alice.PublicKey()},
		{"wrong sender key", bob, ciphertext, eve.PublicKey()},
		{"tampered ciphertext", bob, tampered, alice.PublicKey()},
		{"too short", bob, []byte("short"), alice.PublicKey()},
		{"bad sender key size", bob, ciphertext, []byte{1, 2, 3}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := tt.receiver.Decrypt(tt.ciphertext, tt.senderKey); err == nil {
				t.Error("Decrypt succeeded, want error")
			}
		})
	}
}

func TestEncryptRejectsBadKeySize(t *testing.T) {
	alice := mustKeyPair(t)
	if _, err := alice.Encrypt([]byte("x"), []byte{1, 2, 3}); err == nil {
		t.Error("Encrypt with short public key succeeded, want error")
	}
}

func TestSaveLoadPrivateKey(t *testing.T) {
	kp := mustKeyPair(t)
	// t.TempDir is removed automatically when the test finishes.
	path := filepath.Join(t.TempDir(), "key")

	if err := SavePrivateKey(kp, path); err != nil {
		t.Fatalf("SavePrivateKey: %v", err)
	}

	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("Stat: %v", err)
	}
	if perm := info.Mode().Perm(); perm != 0600 {
		t.Errorf("private key file mode = %o, want 0600", perm)
	}

	loaded, err := LoadPrivateKey(path)
	if err != nil {
		t.Fatalf("LoadPrivateKey: %v", err)
	}
	if !bytes.Equal(loaded.PrivateKey(), kp.PrivateKey()) {
		t.Error("loaded private key differs from saved one")
	}
	// LoadPrivateKey derives the public key; it must match the original.
	if !bytes.Equal(loaded.PublicKey(), kp.PublicKey()) {
		t.Error("derived public key differs from original")
	}
}

func TestLoadPrivateKeyErrors(t *testing.T) {
	dir := t.TempDir()

	if _, err := LoadPrivateKey(filepath.Join(dir, "missing")); err == nil {
		t.Error("loading a missing file succeeded, want error")
	}

	bad := filepath.Join(dir, "bad")
	os.WriteFile(bad, []byte("too short"), 0600)
	if _, err := LoadPrivateKey(bad); err == nil {
		t.Error("loading a wrong-sized key succeeded, want error")
	}
}

func TestBase64PublicKeyRoundTrip(t *testing.T) {
	kp := mustKeyPair(t)

	got, err := Base64ToPublicKey(PublicKeyToBase64(kp.PublicKey()))
	if err != nil {
		t.Fatalf("Base64ToPublicKey: %v", err)
	}
	if !bytes.Equal(got, kp.PublicKey()) {
		t.Error("round-tripped public key differs")
	}

	for _, bad := range []string{"not base64!!", "AAAA", ""} {
		if _, err := Base64ToPublicKey(bad); err == nil {
			t.Errorf("Base64ToPublicKey(%q) succeeded, want error", bad)
		}
	}
}
