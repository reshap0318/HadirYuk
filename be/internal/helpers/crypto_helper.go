package helpers

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"

	"golang.org/x/crypto/bcrypt"
)

// GenerateRandomString generates a cryptographically secure random string.
func GenerateRandomString(length int) (string, error) {
	bytes := make([]byte, length)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}

// hmacSHA256 returns the HMAC-SHA256 of message.
func hmacSHA256(key []byte, message string) []byte {
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(message))
	return mac.Sum(nil)
}

// PasswordCost is the bcrypt cost of every password, so that every login check takes equally long.
const PasswordCost = bcrypt.DefaultCost

// HashString hashes a string using bcrypt.
func HashString(str string) (string, error) {
	hashed, err := bcrypt.GenerateFromPassword([]byte(str), PasswordCost)
	if errors.Is(err, bcrypt.ErrPasswordTooLong) {
		return "", &CustomError{Message: "Password terlalu panjang, paling banyak 72 karakter."}
	}
	if err != nil {
		return "", err
	}
	return string(hashed), nil
}

// HashToken hashes a long random token. Unlike a password hash it is always the same, so it can be looked up.
func HashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// VerifyString verifies a string against its hash.
func VerifyString(str, hash string) error {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(str))
}
