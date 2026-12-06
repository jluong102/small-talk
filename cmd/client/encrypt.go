package main

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"io"
)

// Encrypt message based on secret
func encrypt(plaintext string) (string, error) {
	// Fast return if no secret provided
	if gSecret == "" {
		return plaintext, nil
	}

	block, err := aes.NewCipher([]byte(gSecret))

	if err != nil {
		return "", nil
	}

	gcm, err := cipher.NewGCM(block)

	if err != nil {
		return "", nil
	}

	nonce := make([]byte, gcm.NonceSize())

	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", nil
	}

	ciphertext := gcm.Seal(nonce, nonce, []byte(plaintext), nil)

	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

// Decrypt message recieved
func decrypt(encryptedText string) (string, error) {
	// No secret to decrypt
	if gSecret == "" {
		return encryptedText, nil
	}

	raw, err := base64.StdEncoding.DecodeString(encryptedText)

	if err != nil {
		return "", err
	}

	block, err := aes.NewCipher([]byte(gSecret))

	if err != nil {
		return "", err
	}

	gcm, err := cipher.NewGCM(block)

	if err != nil {
		return "", err
	}

	nonceSize := gcm.NonceSize()

	if len(raw) < nonceSize {
		return "", errors.New("ciphertext too short") // TODO: use better error type
	}

	nonce, encryptedText := raw[:nonceSize], string(raw[nonceSize:])
	plaintext, err := gcm.Open(nil, nonce, []byte(encryptedText), nil)

	if err != nil {
		return "", nil
	}

	return string(plaintext), nil
}
