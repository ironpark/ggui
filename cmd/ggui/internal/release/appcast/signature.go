package appcast

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"strings"
)

// ErrInvalidSignature is returned by VerifyFile when an Ed25519 signature does
// not match the file's contents and public key.
var ErrInvalidSignature = errors.New("invalid Ed25519 signature")

// GenerateKeyPair generates a new Ed25519 key pair in Sparkle 2 base64 format.
// pubBase64 is the 32-byte public key (SUPublicEDKey) and privSeedBase64 is the
// 32-byte private seed (compatible with Sparkle 2's generate_keys).
func GenerateKeyPair() (pubBase64, privSeedBase64 string, err error) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return "", "", fmt.Errorf("generating Ed25519 key pair: %w", err)
	}
	return base64.StdEncoding.EncodeToString(pub), base64.StdEncoding.EncodeToString(priv.Seed()), nil
}

func decodeBase64Key(s string) ([]byte, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil, errors.New("empty base64 value")
	}
	raw, err := base64.StdEncoding.DecodeString(s)
	if err != nil && !strings.Contains(s, "=") {
		raw, err = base64.RawStdEncoding.DecodeString(s)
	}
	if err != nil {
		return nil, errors.New("invalid base64 encoding")
	}
	return raw, nil
}

// ParsePublicKey decodes a base64-encoded 32-byte Ed25519 public key.
func ParsePublicKey(b64 string) (ed25519.PublicKey, error) {
	raw, err := decodeBase64Key(b64)
	if err != nil {
		return nil, fmt.Errorf("parsing Ed25519 public key: %w", err)
	}
	if len(raw) != ed25519.PublicKeySize {
		return nil, fmt.Errorf("parsing Ed25519 public key: got %d bytes, want %d", len(raw), ed25519.PublicKeySize)
	}
	return ed25519.PublicKey(raw), nil
}

// ParsePrivateKey decodes a base64-encoded Ed25519 private key. It accepts both
// a 32-byte seed (Sparkle 2's format) and a 64-byte full Ed25519 private key.
// Returned errors never include the key material.
func ParsePrivateKey(b64 string) (ed25519.PrivateKey, error) {
	raw, err := decodeBase64Key(b64)
	if err != nil {
		return nil, fmt.Errorf("parsing Ed25519 private key: %w", err)
	}
	switch len(raw) {
	case ed25519.SeedSize:
		return ed25519.NewKeyFromSeed(raw), nil
	case ed25519.PrivateKeySize:
		derived := ed25519.NewKeyFromSeed(raw[:ed25519.SeedSize])
		if !bytes.Equal(derived, raw) {
			return nil, errors.New("parsing Ed25519 private key: embedded public key does not match seed")
		}
		return ed25519.PrivateKey(raw), nil
	default:
		return nil, fmt.Errorf("parsing Ed25519 private key: got %d bytes, want %d (seed) or %d (full key)",
			len(raw), ed25519.SeedSize, ed25519.PrivateKeySize)
	}
}

// PublicKeyFromPrivate derives the base64-encoded 32-byte Ed25519 public key
// corresponding to privBase64.
func PublicKeyFromPrivate(privBase64 string) (string, error) {
	priv, err := ParsePrivateKey(privBase64)
	if err != nil {
		return "", err
	}
	pub := priv.Public().(ed25519.PublicKey)
	return base64.StdEncoding.EncodeToString(pub), nil
}

// SignFile signs the exact raw bytes of path with privBase64 (Sparkle 2
// Ed25519 format) and returns the base64 signature, file size in bytes, and
// lowercase hex SHA-256 digest.
func SignFile(privBase64, path string) (sigBase64 string, size int64, sha256Hex string, err error) {
	priv, err := ParsePrivateKey(privBase64)
	if err != nil {
		return "", 0, "", err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return "", 0, "", err
	}
	sum := sha256.Sum256(data)
	sig := ed25519.Sign(priv, data)
	return base64.StdEncoding.EncodeToString(sig), int64(len(data)), hex.EncodeToString(sum[:]), nil
}

// VerifyFile verifies that sigBase64 is a valid Sparkle 2 Ed25519 signature
// over the exact raw bytes of path under pubBase64.
func VerifyFile(pubBase64, path, sigBase64 string) error {
	pub, err := ParsePublicKey(pubBase64)
	if err != nil {
		return err
	}
	sig, err := decodeBase64Key(sigBase64)
	if err != nil {
		return fmt.Errorf("parsing Ed25519 signature: %w", err)
	}
	if len(sig) != ed25519.SignatureSize {
		return fmt.Errorf("parsing Ed25519 signature: got %d bytes, want %d", len(sig), ed25519.SignatureSize)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if !ed25519.Verify(pub, data, sig) {
		return ErrInvalidSignature
	}
	return nil
}
