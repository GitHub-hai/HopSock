package config

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"strings"
	"sync"

	"github.com/denisbrodbeck/machineid"
	"golang.org/x/crypto/pbkdf2"
)

const (
	encPrefix      = "enc:v1:"
	machineAppID   = "hopsock-desktop-v1"
	credentialSalt = "HopSock::AES256GCM::CredentialSalt::v1"
	pbkdf2Rounds   = 10000
	aesKeySize     = 32
	gcmNonceSize   = 12
)

var (
	cachedKeyOnce sync.Once
	cachedKey     []byte
	cachedKeyErr  error

	// keyProvider 允许测试替换密钥来源以模拟跨设备解密失败。
	keyProvider = getOrDeriveMachineKey
)

func getOrDeriveMachineKey() ([]byte, error) {
	cachedKeyOnce.Do(func() {
		cachedKey, cachedKeyErr = deriveMachineKey()
	})
	return cachedKey, cachedKeyErr
}

func deriveMachineKey() ([]byte, error) {
	id, err := machineid.ProtectedID(machineAppID)
	if err != nil || strings.TrimSpace(id) == "" {
		rawID, rawErr := machineid.ID()
		if rawErr != nil || strings.TrimSpace(rawID) == "" {
			if err == nil {
				err = rawErr
			}
			return nil, fmt.Errorf("failed to retrieve machine ID: %w", err)
		}
		id = rawID
	}

	key := pbkdf2.Key([]byte(id), []byte(credentialSalt), pbkdf2Rounds, aesKeySize, sha256.New)
	return key, nil
}

// IsEncryptedValue 判断字符串是否已是 enc:v1: 密文格式。
func IsEncryptedValue(val string) bool {
	return strings.HasPrefix(val, encPrefix)
}

// EncryptSecret 使用设备绑定密钥和 AES-256-GCM 加密敏感字符串，返回 enc:v1:<base64(nonce+ciphertext)>。
func EncryptSecret(plain string) (string, error) {
	if plain == "" {
		return "", nil
	}
	if IsEncryptedValue(plain) {
		return plain, nil
	}

	key, err := keyProvider()
	if err != nil {
		return "", err
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return "", fmt.Errorf("failed to initialize AES cipher: %w", err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("failed to initialize GCM: %w", err)
	}

	nonce := make([]byte, gcmNonceSize)
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", fmt.Errorf("failed to generate random nonce: %w", err)
	}

	sealed := gcm.Seal(nonce, nonce, []byte(plain), nil)
	return encPrefix + base64.StdEncoding.EncodeToString(sealed), nil
}

// DecryptSecret 解密 enc:v1: 格式字符串；若不以 enc:v1: 开头则视为旧版明文原样返回。
func DecryptSecret(val string) (plain string, wasEncrypted bool, err error) {
	if val == "" {
		return "", false, nil
	}
	if !IsEncryptedValue(val) {
		return val, false, nil
	}

	encoded := strings.TrimPrefix(val, encPrefix)
	raw, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return "", true, fmt.Errorf("failed to decode base64 ciphertext: %w", err)
	}
	if len(raw) <= gcmNonceSize {
		return "", true, errors.New("invalid ciphertext length")
	}

	key, err := keyProvider()
	if err != nil {
		return "", true, err
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return "", true, fmt.Errorf("failed to initialize AES cipher: %w", err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", true, fmt.Errorf("failed to initialize GCM: %w", err)
	}

	nonce := raw[:gcmNonceSize]
	ciphertext := raw[gcmNonceSize:]
	plainBytes, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return "", true, fmt.Errorf("AES-GCM authentication failed: %w", err)
	}
	return string(plainBytes), true, nil
}
