// Package secure encrypts employee identity and bank account values before
// they are stored. Only the last four characters are kept in clear text for
// display; the full value is decrypted on demand by an authorised admin.
package secure

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"unicode"
)

var (
	// ErrNotConfigured means DATA_ENCRYPTION_KEY is empty. The secure
	// endpoints refuse to write or reveal data instead of storing plaintext.
	ErrNotConfigured = errors.New("DATA_ENCRYPTION_KEY is not configured")
	// ErrInvalidCiphertext means the stored value was truncated or tampered.
	ErrInvalidCiphertext = errors.New("invalid ciphertext")
)

// Cipher encrypts values with AES-256-GCM. The nonce is prepended to the
// ciphertext, so a stored value is self-contained.
type Cipher struct {
	aead   cipher.AEAD
	macKey []byte
}

// NewCipher builds a Cipher from a 32-byte key encoded as hex, base64, or raw
// text. An empty key returns ErrNotConfigured.
func NewCipher(encoded string) (*Cipher, error) {
	encoded = strings.TrimSpace(encoded)
	if encoded == "" {
		return nil, ErrNotConfigured
	}
	key, err := decodeKey(encoded)
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("create cipher: %w", err)
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("create gcm: %w", err)
	}
	// A separate MAC key keeps fingerprints from being reversible with the
	// AES key alone and from correlating with ciphertext.
	h := sha256.New()
	h.Write(key)
	h.Write([]byte(":fingerprint"))
	return &Cipher{aead: aead, macKey: h.Sum(nil)}, nil
}

func decodeKey(encoded string) ([]byte, error) {
	if len(encoded) == 32 {
		return []byte(encoded), nil
	}
	if len(encoded) == 64 {
		if key, err := hex.DecodeString(encoded); err == nil {
			return key, nil
		}
	}
	for _, enc := range []*base64.Encoding{
		base64.StdEncoding, base64.RawStdEncoding,
		base64.URLEncoding, base64.RawURLEncoding,
	} {
		if key, err := enc.DecodeString(encoded); err == nil && len(key) == 32 {
			return key, nil
		}
	}
	return nil, errors.New("DATA_ENCRYPTION_KEY must be 32 raw bytes, 64 hex characters, or base64 of 32 bytes")
}

// Encrypt returns nonce||ciphertext(plaintext).
func (c *Cipher) Encrypt(plaintext string) ([]byte, error) {
	nonce := make([]byte, c.aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, fmt.Errorf("generate nonce: %w", err)
	}
	return c.aead.Seal(nonce, nonce, []byte(plaintext), nil), nil
}

// Decrypt opens a value produced by Encrypt.
func (c *Cipher) Decrypt(ciphertext []byte) (string, error) {
	nonceSize := c.aead.NonceSize()
	if len(ciphertext) < nonceSize {
		return "", ErrInvalidCiphertext
	}
	plaintext, err := c.aead.Open(nil, ciphertext[:nonceSize], ciphertext[nonceSize:], nil)
	if err != nil {
		return "", ErrInvalidCiphertext
	}
	return string(plaintext), nil
}

// Fingerprint returns a stable HMAC for duplicate detection without storing
// the value. It must never be exposed to clients.
func (c *Cipher) Fingerprint(plaintext string) []byte {
	mac := hmac.New(sha256.New, c.macKey)
	mac.Write([]byte(plaintext))
	return mac.Sum(nil)
}

// Normalize removes separators commonly typed in NIK, NPWP, and account
// numbers so the last four digits and fingerprints are stable.
func Normalize(value string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return r
		}
		return -1
	}, value)
}

// Last4 returns the last four characters of the normalised value.
func Last4(value string) string {
	v := Normalize(value)
	runes := []rune(v)
	if len(runes) <= 4 {
		return v
	}
	return string(runes[len(runes)-4:])
}
