package service

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLocalFileSecretCipher_EncryptDecrypt_And_Security(t *testing.T) {
	keyPath := filepath.Join(t.TempDir(), "vault.key")
	c := newLocalSecretCipher(keyPath)

	plain := "s3cr3t-vps-password!@#"
	enc1, err := c.Encrypt(plain)
	if err != nil {
		t.Fatalf("Encrypt #1 failed: %v", err)
	}
	if !strings.HasPrefix(enc1, secretCipherPrefx) {
		t.Fatalf("expected prefix %q, got %q", secretCipherPrefx, enc1)
	}
	if strings.Contains(enc1, plain) {
		t.Fatalf("ciphertext must not contain plaintext")
	}

	enc2, err := c.Encrypt(plain)
	if err != nil {
		t.Fatalf("Encrypt #2 failed: %v", err)
	}
	if enc1 == enc2 {
		t.Fatalf("expected unique random nonces on repeated encryption")
	}

	// Verify 0600 permissions on created vault key file
	fi, err := os.Stat(keyPath)
	if err != nil {
		t.Fatalf("stat key file: %v", err)
	}
	if fi.Mode().Perm() != 0600 {
		t.Fatalf("expected key file perm 0600, got %v", fi.Mode().Perm())
	}

	// Reload cipher from disk and verify decryption succeeds
	reloaded := newLocalSecretCipher(keyPath)
	dec, err := reloaded.Decrypt(enc1)
	if err != nil {
		t.Fatalf("Decrypt after reload failed: %v", err)
	}
	if dec != plain {
		t.Fatalf("decrypted mismatch: got %q, want %q", dec, plain)
	}

	// Empty round-trip
	if e, err := c.Encrypt(""); err != nil || e != "" {
		t.Fatalf("expected empty encrypt to return \"\", got %q err=%v", e, err)
	}
	if d, err := c.Decrypt(""); err != nil || d != "" {
		t.Fatalf("expected empty decrypt to return \"\", got %q err=%v", d, err)
	}

	// Missing prefix & tampered ciphertext rejection
	if _, err := c.Decrypt("not-encrypted"); err == nil {
		t.Fatalf("expected error for ciphertext without version prefix")
	}
	tampered := enc1[:len(enc1)-2] + "AA"
	if tampered == enc1 {
		tampered = enc1[:len(enc1)-2] + "BB"
	}
	if _, err := c.Decrypt(tampered); err == nil {
		t.Fatalf("expected GCM authentication error for tampered ciphertext")
	}
}
