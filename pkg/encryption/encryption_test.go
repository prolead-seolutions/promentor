package encryption

import (
	"testing"
)

func TestEncryptDecrypt(t *testing.T) {
	plaintext := "JBSWY3DPEHPK3PXP" // Example MFA secret

	encrypted, err := Encrypt(plaintext)
	if err != nil {
		t.Fatalf("unexpected encryption error: %v", err)
	}

	if encrypted == plaintext {
		t.Fatal("ciphertext should not match plaintext")
	}

	decrypted, err := Decrypt(encrypted)
	if err != nil {
		t.Fatalf("unexpected decryption error: %v", err)
	}

	if decrypted != plaintext {
		t.Fatalf("expected decrypted %s, got %s", plaintext, decrypted)
	}
}

func TestDecryptInvalidCiphertext(t *testing.T) {
	_, err := Decrypt("invalid-base64-payload")
	if err == nil {
		t.Error("expected error for invalid ciphertext, got nil")
	}
}
