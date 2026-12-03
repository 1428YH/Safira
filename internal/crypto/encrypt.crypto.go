package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"errors"
	"io"
	"safira/internal/config"
)

func loadKey() ([]byte, error) {
	key := []byte(config.C.ENCRYPT_KEY)
	if len(key) != 16 && len(key) != 24 && len(key) != 32 {
		return nil, errors.New("invalid key size: must be 16, 24, or 32 bytes")
	}

	return key, nil
}

func Encrypt(value string) ([]byte, error) {
	key, err := loadKey()
	if err != nil {
		return nil, err
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}

	cipherTxt := gcm.Seal(nonce, nonce, []byte(value), nil)

	return cipherTxt, nil
}

func Decrypt(cipherTxt []byte) (string, error) {
	key, err := loadKey()
	if err != nil {
		return "", err
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	nonceSize := gcm.NonceSize()
	if len(cipherTxt) < nonceSize {
		return "", errors.New("ciphertext too short")
	}

	nonce, cipherTxt := cipherTxt[:nonceSize], cipherTxt[nonceSize:]
	plainTxt, err := gcm.Open(nil, nonce, cipherTxt, nil)
	if err != nil {
		return "", err
	}

	return string(plainTxt), nil
}