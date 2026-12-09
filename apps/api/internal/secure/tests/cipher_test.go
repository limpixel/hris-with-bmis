package secure_test

import (
	"bytes"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"testing"

	"gitlab.com/internship-nusa-tekno-global/human-resource-information-system-2.0/hris/apps/api/internal/secure"
)

const rawKey = "0123456789abcdef0123456789abcdef"

func TestNewCipherAcceptsKeyFormats(t *testing.T) {
	t.Parallel()

	key := []byte(rawKey)
	formats := map[string]string{
		"raw":    rawKey,
		"hex":    hex.EncodeToString(key),
		"base64": base64.StdEncoding.EncodeToString(key),
	}
	for name, value := range formats {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if _, err := secure.NewCipher(value); err != nil {
				t.Fatalf("NewCipher(%q) error = %v", value, err)
			}
		})
	}
}

func TestNewCipherRejectsMissingOrShortKey(t *testing.T) {
	t.Parallel()

	if _, err := secure.NewCipher(""); !errors.Is(err, secure.ErrNotConfigured) {
		t.Errorf("NewCipher(empty) error = %v, want ErrNotConfigured", err)
	}
	if _, err := secure.NewCipher("too-short"); err == nil {
		t.Error("NewCipher(too-short) error = nil, want error")
	}
}

func TestEncryptDecryptRoundTrip(t *testing.T) {
	t.Parallel()

	c, err := secure.NewCipher(rawKey)
	if err != nil {
		t.Fatal(err)
	}
	for _, value := range []string{
		"3171234567890001",
		"09.123.456.7-901.000",
		"1234567890",
	} {
		ciphertext, err := c.Encrypt(value)
		if err != nil {
			t.Fatalf("Encrypt(%q) error = %v", value, err)
		}
		if bytes.Contains(ciphertext, []byte(value)) {
			t.Errorf("ciphertext contains plaintext %q", value)
		}
		got, err := c.Decrypt(ciphertext)
		if err != nil {
			t.Fatalf("Decrypt() error = %v", err)
		}
		if got != value {
			t.Errorf("Decrypt() = %q, want %q", got, value)
		}
	}
}

func TestDecryptRejectsTamperedOrForeignCiphertext(t *testing.T) {
	t.Parallel()

	c, err := secure.NewCipher(rawKey)
	if err != nil {
		t.Fatal(err)
	}
	other, err := secure.NewCipher("fedcba9876543210fedcba9876543210")
	if err != nil {
		t.Fatal(err)
	}
	ciphertext, err := c.Encrypt("3171234567890001")
	if err != nil {
		t.Fatal(err)
	}
	ciphertext[len(ciphertext)-1] ^= 0xff
	if _, err := c.Decrypt(ciphertext); !errors.Is(err, secure.ErrInvalidCiphertext) {
		t.Errorf("Decrypt(tampered) error = %v, want ErrInvalidCiphertext", err)
	}
	foreign, err := other.Encrypt("3171234567890001")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.Decrypt(foreign); !errors.Is(err, secure.ErrInvalidCiphertext) {
		t.Errorf("Decrypt(foreign) error = %v, want ErrInvalidCiphertext", err)
	}
}

func TestFingerprintIsStableAndKeyed(t *testing.T) {
	t.Parallel()

	c, err := secure.NewCipher(rawKey)
	if err != nil {
		t.Fatal(err)
	}
	other, err := secure.NewCipher("fedcba9876543210fedcba9876543210")
	if err != nil {
		t.Fatal(err)
	}
	a := c.Fingerprint("3171234567890001")
	b := c.Fingerprint("3171234567890001")
	if !bytes.Equal(a, b) {
		t.Error("fingerprint is not stable")
	}
	if bytes.Equal(a, c.Fingerprint("3171234567890002")) {
		t.Error("different values produced the same fingerprint")
	}
	if bytes.Equal(a, other.Fingerprint("3171234567890001")) {
		t.Error("different keys produced the same fingerprint")
	}
}

func TestNormalizeAndLast4(t *testing.T) {
	t.Parallel()

	cases := map[string]string{
		"3171234567890001":     "3171234567890001",
		"09.123.456.7-901.000": "091234567901000",
		"1234 5678 9012 3456":  "1234567890123456",
		"AB-12 34":             "AB1234",
	}
	for input, want := range cases {
		if got := secure.Normalize(input); got != want {
			t.Errorf("Normalize(%q) = %q, want %q", input, got, want)
		}
	}
	if got := secure.Last4("09.123.456.7-901.000"); got != "1000" {
		t.Errorf("Last4() = %q, want 1000", got)
	}
	if got := secure.Last4("12"); got != "12" {
		t.Errorf("Last4(short) = %q, want 12", got)
	}
}
