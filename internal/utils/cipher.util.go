package utils

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"fmt"
	"io"
	"safira/config"
)

func Encrypt(value string) ([]byte, error) {
	block, err := aes.NewCipher([]byte(config.LoadEnv("CipherKey")))
	if err != nil {
		return nil, fmt.Errorf("failed to create new cipher: %v", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("failed to create gcm: %v", err)
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, fmt.Errorf("failed to generate nonce: %v", err)
	}

	ciphervalue := gcm.Seal(nonce, nonce, []byte(value), nil)

	return ciphervalue, nil
}