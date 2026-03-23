package main

import (
	"crypto/sha256"
	"encoding/hex"
)

func hashPIN(pin string) string {
	hash := sha256.Sum256([]byte(pin))
	return hex.EncodeToString(hash[:])
}
