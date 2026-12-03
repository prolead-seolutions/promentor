package encryption

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"io"
	"sync"

	"promentor/pkg/config"
)

var (
	aeadMu     sync.RWMutex
	cachedAEAD cipher.AEAD
	cachedKey  string
)

func getAEAD() (cipher.AEAD, error) {
	key := config.Get("ENCRYPTION_KEY", "super-secret-32-byte-key-here-xx")
	if len(key) != 32 {
		return nil, errors.New("encryption key must be exactly 32 bytes")
	}

	aeadMu.RLock()
	if cachedAEAD != nil && cachedKey == key {
		gcm := cachedAEAD
		aeadMu.RUnlock()
		return gcm, nil
	}
	aeadMu.RUnlock()

	aeadMu.Lock()
	defer aeadMu.Unlock()
	if cachedAEAD != nil && cachedKey == key {
		return cachedAEAD, nil
	}

	block, err := aes.NewCipher([]byte(key))
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	cachedAEAD = gcm
	cachedKey = key
	return gcm, nil
}

// Encrypt encrypts plain text string into base64 encoded string using AES-GCM
func Encrypt(text string) (string, error) {
	aesGCM, err := getAEAD()
	if err != nil {
		return "", err
	}

	plaintext := []byte(text)
	nonce := make([]byte, aesGCM.NonceSize())
	if _, err = io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}

	ciphertext := aesGCM.Seal(nonce, nonce, plaintext, nil)
	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

// Decrypt decrypts base64 encoded string back to plain text string using AES-GCM
func Decrypt(encrypted string) (string, error) {
	enc, err := base64.StdEncoding.DecodeString(encrypted)
	if err != nil {
		return "", err
	}

	aesGCM, err := getAEAD()
	if err != nil {
		return "", err
	}

	nonceSize := aesGCM.NonceSize()
	if len(enc) < nonceSize {
		return "", errors.New("ciphertext too short")
	}

	nonce, ciphertext := enc[:nonceSize], enc[nonceSize:]
	plaintext, err := aesGCM.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return "", err
	}

	return string(plaintext), nil
}
