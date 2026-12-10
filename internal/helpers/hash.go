package helpers

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
)

const HashSHA256Header = "HashSHA256"

func HashSHA256(value []byte, key string) string {
	mac := hmac.New(sha256.New, []byte(key))
	_, _ = mac.Write(value)

	return base64.StdEncoding.EncodeToString(mac.Sum(nil))
}

func ValidHashSHA256(value []byte, key string, hash string) bool {
	expected := HashSHA256(value, key)
	return hmac.Equal([]byte(hash), []byte(expected))
}
