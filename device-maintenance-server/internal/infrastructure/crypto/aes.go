package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"strings"

	"golang.org/x/crypto/pbkdf2"
)

const (
	encryptionKey = "11111111111111111111111111111111" // 32-byte key for AES-256
)

var (
	ErrInvalidKey   = errors.New("invalid encryption key")
	ErrInvalidInput = errors.New("invalid input data")
)

// EncryptPassword encrypts a password using AES-256-ECB
func EncryptPassword(password string) (string, error) {
	return EncryptWithKey(password, encryptionKey)
}

// DecryptPassword decrypts a password using AES-256-ECB
func DecryptPassword(encrypted string) (string, error) {
	return DecryptWithKey(encrypted, encryptionKey)
}

// EncryptWithKey encrypts data using AES-256-ECB with a custom key
func EncryptWithKey(data, key string) (string, error) {
	if key == "" {
		return "", ErrInvalidKey
	}

	// Derive a proper 32-byte key using PBKDF2
	derivedKey := pbkdf2.Key([]byte(key), []byte("salt"), 10000, 32, sha256.New)

	block, err := aes.NewCipher(derivedKey)
	if err != nil {
		return "", err
	}

	// Pad the data to block size
	padded := pkcs7Pad([]byte(data), block.BlockSize())

	// ECB mode encryption
	encrypted := make([]byte, len(padded))
	mode := cipher.NewECBEncrypter(block)
	mode.CryptBlocks(encrypted, padded)

	return base64.StdEncoding.EncodeToString(encrypted), nil
}

// DecryptWithKey decrypts data using AES-256-ECB with a custom key
func DecryptWithKey(encrypted string, key string) (string, error) {
	if key == "" {
		return "", ErrInvalidKey
	}

	// Decode base64
	ciphertext, err := base64.StdEncoding.DecodeString(encrypted)
	if err != nil {
		return "", err
	}

	// Derive the same key
	derivedKey := pbkdf2.Key([]byte(key), []byte("salt"), 10000, 32, sha256.New)

	block, err := aes.NewCipher(derivedKey)
	if err != nil {
		return "", err
	}

	// Check if ciphertext length is valid for AES block size
	if len(ciphertext)%block.BlockSize() != 0 {
		return "", ErrInvalidInput
	}

	// ECB mode decryption
	decrypted := make([]byte, len(ciphertext))
	mode := cipher.NewECBDecrypter(block)
	mode.CryptBlocks(decrypted, ciphertext)

	// Remove padding
	unpadded := pkcs7Unpad(decrypted)

	return string(unpadded), nil
}

// EncryptPasswordFile encrypts an entire password file
func EncryptPasswordFile(content string) (string, error) {
	return EncryptWithKey(content, encryptionKey+"_file")
}

// DecryptPasswordFile decrypts an entire password file
func DecryptPasswordFile(encrypted string) (string, error) {
	return DecryptWithKey(encrypted, encryptionKey+"_file")
}

// pkcs7Pad implements PKCS#7 padding
func pkcs7Pad(data []byte, blockSize int) []byte {
	padding := blockSize - len(data)%blockSize
	padText := bytes.Repeat([]byte{byte(padding)}, padding)
	return append(data, padText...)
}

// pkcs7Unpad removes PKCS#7 padding
func pkcs7Unpad(data []byte) []byte {
	if len(data) == 0 {
		return data
	}

	padding := int(data[len(data)-1])
	if padding < 1 || padding > aes.BlockSize {
		return data // Invalid padding, return as-is
	}

	return data[:len(data)-padding]
}