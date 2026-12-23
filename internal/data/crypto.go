package data

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"errors"
)

func generateKey() ([32]byte, error) {
	var key [32]byte

	_, err := rand.Read(key[:])
	if err != nil {
		return key, err
	}

	return key, nil
}

func encrypt(key [32]byte, text []byte) ([]byte, error) {
	block, err := aes.NewCipher(key[:])

	if err != nil {
		return nil, err
	}

	gcm, err := cipher.NewGCM(block)

	if err != nil {
		return nil, err
	}

	nonce := make([]byte, gcm.NonceSize())
	_, err = rand.Read(nonce)

	if err != nil {
		return nil, err
	}

	ciphertext := gcm.Seal(nonce, nonce, text, nil)

	return ciphertext, nil
}

func decrypt(key [32]byte, text []byte) ([]byte, error) {
	block, err := aes.NewCipher(key[:])

	if err != nil {
		return nil, err
	}

	gcm, err := cipher.NewGCM(block)

	if err != nil {
		return nil, err
	}

	nonceSize := gcm.NonceSize()

	if len(text) < nonceSize {
		return nil, errors.New("text to short")
	}

	nonce, actualText := text[:nonceSize], text[nonceSize:]

	plainText, err := gcm.Open(nil, nonce, actualText, nil)
	if err != nil {
		return nil, err // Only should fire if data was tampered with or wrong key
	}

	return plainText, nil
}
