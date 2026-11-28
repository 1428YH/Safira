package crypto

import (
	"crypto"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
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

func Encrypt(value string) (string, error){
	key, err := loadKey()
	if err != nil {
		return "", err
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return "", nil
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", nil
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}

	cipherTxt := gcm.Seal(nonce, nonce, []byte(value), nil)
	
	return base64.StdEncoding.EncodeToString(cipherTxt), nil
}