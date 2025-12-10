package utils

import (
	"crypto/rand"
	"encoding/hex"
)

func GenerateRandomString(bytes int) (string, error) {
	b := make([]byte, bytes)
	_, err := rand.Read(b) // Criptográficamente seguro
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
