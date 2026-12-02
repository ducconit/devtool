package service

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"devtool/internal/domain"
)

const (
	vaultKeyEnvVar    = "DEVTOOL_VAULT_KEY_PATH"
	secretCipherPrefx = "enc:v1:"
	aes256KeyBytes    = 32
)

type localFileSecretCipher struct {
	mu      sync.Mutex
	keyPath string
	key     []byte
}

func newLocalSecretCipher(keyPath string) SecretCipher {
	return &localFileSecretCipher{
		keyPath: strings.TrimSpace(keyPath),
	}
}

func (c *localFileSecretCipher) resolveKeyPath() (string, error) {
	if c.keyPath != "" {
		return c.keyPath, nil
	}
	if envPath := strings.TrimSpace(os.Getenv(vaultKeyEnvVar)); envPath != "" {
		return envPath, nil
	}
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return filepath.Join(".", "data", "vault.key"), nil
	}
	return filepath.Join(homeDir, ".devtool", "vault.key"), nil
}

func decodeVaultKeyHex(raw []byte) ([]byte, error) {
	trimmed := strings.TrimSpace(string(raw))
	key, err := hex.DecodeString(trimmed)
	if err != nil {
		return nil, fmt.Errorf("decode vault key hex: %w", err)
	}
	if len(key) != aes256KeyBytes {
		return nil, fmt.Errorf("invalid vault key length: got %d bytes, want %d", len(key), aes256KeyBytes)
	}
	return key, nil
}

func (c *localFileSecretCipher) loadOrCreateKey() ([]byte, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if len(c.key) == aes256KeyBytes {
		return c.key, nil
	}

	path, err := c.resolveKeyPath()
	if err != nil {
		return nil, err
	}

	if existing, err := os.ReadFile(path); err == nil {
		key, decErr := decodeVaultKeyHex(existing)
		if decErr != nil {
			return nil, decErr
		}
		_ = os.Chmod(path, 0600)
		c.key = key
		return c.key, nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("read vault key: %w", err)
	}

	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return nil, fmt.Errorf("create vault directory: %w", err)
	}

	rawKey := make([]byte, aes256KeyBytes)
	if _, err := io.ReadFull(rand.Reader, rawKey); err != nil {
		return nil, fmt.Errorf("generate vault key: %w", err)
	}
	hexPayload := []byte(hex.EncodeToString(rawKey) + "\n")

	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		if os.IsExist(err) {
			existing, readErr := os.ReadFile(path)
			if readErr != nil {
				return nil, fmt.Errorf("read existing vault key: %w", readErr)
			}
			key, decErr := decodeVaultKeyHex(existing)
			if decErr != nil {
				return nil, decErr
			}
			_ = os.Chmod(path, 0600)
			c.key = key
			return c.key, nil
		}
		return nil, fmt.Errorf("create vault key file: %w", err)
	}

	_, writeErr := f.Write(hexPayload)
	closeErr := f.Close()
	if writeErr != nil {
		return nil, fmt.Errorf("write vault key file: %w", writeErr)
	}
	if closeErr != nil {
		return nil, fmt.Errorf("close vault key file: %w", closeErr)
	}
	_ = os.Chmod(path, 0600)
	c.key = rawKey
	return c.key, nil
}

func (c *localFileSecretCipher) Encrypt(plaintext string) (string, error) {
	if plaintext == "" {
		return "", nil
	}
	key, err := c.loadOrCreateKey()
	if err != nil {
		return "", err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", fmt.Errorf("init AES cipher: %w", err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("init AES-GCM: %w", err)
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", fmt.Errorf("generate nonce: %w", err)
	}
	sealed := gcm.Seal(nonce, nonce, []byte(plaintext), nil)
	return secretCipherPrefx + base64.StdEncoding.EncodeToString(sealed), nil
}

func (c *localFileSecretCipher) Decrypt(encoded string) (string, error) {
	if encoded == "" {
		return "", nil
	}
	if !strings.HasPrefix(encoded, secretCipherPrefx) {
		return "", fmt.Errorf("%w: unsupported secret ciphertext format", domain.ErrInvalidState)
	}
	payloadB64 := strings.TrimPrefix(encoded, secretCipherPrefx)
	raw, err := base64.StdEncoding.DecodeString(payloadB64)
	if err != nil {
		return "", fmt.Errorf("%w: decode secret ciphertext: %v", domain.ErrInvalidState, err)
	}

	key, err := c.loadOrCreateKey()
	if err != nil {
		return "", err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", fmt.Errorf("init AES cipher: %w", err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("init AES-GCM: %w", err)
	}
	if len(raw) < gcm.NonceSize() {
		return "", fmt.Errorf("%w: malformed secret ciphertext", domain.ErrInvalidState)
	}
	nonce := raw[:gcm.NonceSize()]
	ciphertext := raw[gcm.NonceSize():]
	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return "", fmt.Errorf("%w: decrypt secret: %v", domain.ErrInvalidState, err)
	}
	return string(plaintext), nil
}
