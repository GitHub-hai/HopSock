package config

import (
	"crypto/sha256"
	"strings"
	"testing"
)

func TestEncryptDecryptRoundTripAndRandomNonce(t *testing.T) {
	secret := "my-super-secret-ssh-pass!@#"

	c1, err := EncryptSecret(secret)
	if err != nil {
		t.Fatalf("EncryptSecret 1 failed: %v", err)
	}
	c2, err := EncryptSecret(secret)
	if err != nil {
		t.Fatalf("EncryptSecret 2 failed: %v", err)
	}

	if !strings.HasPrefix(c1, encPrefix) || !strings.HasPrefix(c2, encPrefix) {
		t.Fatalf("expected enc:v1: prefix, got %q and %q", c1, c2)
	}
	if c1 == c2 {
		t.Fatalf("expected distinct ciphertexts due to random 12-byte nonce")
	}

	// 已加密值再次调用 EncryptSecret 不应重复加密
	c1Again, err := EncryptSecret(c1)
	if err != nil || c1Again != c1 {
		t.Fatalf("expected idempotent EncryptSecret on encrypted value, got %q err=%v", c1Again, err)
	}

	p1, wasEnc, err := DecryptSecret(c1)
	if err != nil || !wasEnc || p1 != secret {
		t.Fatalf("DecryptSecret failed: plain=%q wasEnc=%v err=%v", p1, wasEnc, err)
	}

	// 明文直通
	plain, wasEncPlain, err := DecryptSecret("legacy-plain")
	if err != nil || wasEncPlain || plain != "legacy-plain" {
		t.Fatalf("expected plaintext passthrough, got %q wasEnc=%v err=%v", plain, wasEncPlain, err)
	}
}

func TestDecryptFailsOnDifferentMachineKey(t *testing.T) {
	origProvider := keyProvider
	defer func() { keyProvider = origProvider }()

	keyA := sha256.Sum256([]byte("machine-A"))
	keyB := sha256.Sum256([]byte("machine-B"))

	keyProvider = func() ([]byte, error) { return keyA[:], nil }
	enc, err := EncryptSecret("top-secret")
	if err != nil {
		t.Fatalf("encrypt with keyA failed: %v", err)
	}

	keyProvider = func() ([]byte, error) { return keyB[:], nil }
	_, wasEnc, err := DecryptSecret(enc)
	if !wasEnc || err == nil {
		t.Fatalf("expected decryption error with different machine key, got wasEnc=%v err=%v", wasEnc, err)
	}
}
