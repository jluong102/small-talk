package main

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"io"
)

const (
	SALT_SIZE = 16
	KEY_SIZE = 32
)

// Make sure we have 32 bytes
func deriveKey(salt []byte) ([]byte, error) {
	const pbkdf2Iter = 600_000

	// salt := make([]byte, saltSize)

	// if _, err := io.ReadFull(rand.Reader, salt); err != nil {
	// 	return nil, err
	// }

	return pbkdf2.Key(sha256.New, gSecret, salt, pbkdf2Iter, KEY_SIZE)
}

// Encrypt message based on secret
func encrypt(plaintext string) (string, error) {
	// Fast return if no secret provided
	if gSecret == "" {
		return plaintext, nil
	}

	salt := make([]byte, saltSize)

	if _, err := io.ReadFull(rand.Reader, salt); err != nil {
		return nil, err
	}

	key, err := deriveKey(salt)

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

	nonce := make([]byte, gcm.NonceSize())

	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}

	ciphertext := make([]byte, 0, SALT_SIZE + len(nonce) + len(plaintext) + gcm.Overhead())
	ciphertext = append(ciphertext, salt...)
	ciphertext = append(ciphertext, nonce...)
	ciphertext = gcm.Seal(nonce, nonce, []byte(plaintext), nil)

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

	// key, err := deriveKey()

	// if err != nil {
	// 	return "", err
	// }

	block, err := aes.NewCipher(make([]byte, KEY_SIZE))

	if err != nil {
		return "", err
	}

	gcm, err := cipher.NewGCM(block)

	if err != nil {
		return "", err
	}

	minLen := SALT_SIZE + gcm.NonceSize() + gcm.Overhear()

	if len(raw) < minLen {
		return "", errors.New("ciphertext too short") // TODO: use better error type
	}

	salt := raw[:SALT_SIZE]
	nonce := raw[SALT_SIZE: SALT_SIZE+ gcm.Overheard()]
	ciphertext := raw[SALT_SIZE]+gcm.NonceSize()]

	key, err := deriveKey(saly)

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

	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)

	if err != nil {
		return "", err
	}

	// nonceSize := gcm.NonceSize()

	// if len(raw) < nonceSize {
	// 	return "", errors.New("ciphertext too short") // TODO: use better error type
	// }

	// nonce, encryptedText := raw[:nonceSize], string(raw[nonceSize:])
	// plaintext, err := gcm.Open(nil, nonce, []byte(encryptedText), nil)

	// if err != nil {
	// 	return "", err
111	// }

	return string(plaintext), nil
}

