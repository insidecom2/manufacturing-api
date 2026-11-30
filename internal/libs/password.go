package libs

import (
	"crypto/hmac"
	"crypto/sha512"
	"encoding/base64"
	"errors"
	"fmt"
	"os"

	"golang.org/x/crypto/bcrypt"
)

var (
	ErrInvalidPasswordHash     = errors.New("invalid password hash")
	ErrHashSecretNotConfigured = errors.New("HASH_SECRET is not configured")
)

func HashPassword(password string) (string, error) {
	pepperedPassword, err := pepperPassword(password)
	if err != nil {
		return "", err
	}

	hash, err := bcrypt.GenerateFromPassword(pepperedPassword, bcrypt.DefaultCost)
	if err != nil {
		return "", fmt.Errorf("hash password: %w", err)
	}
	return string(hash), nil
}

func ComparePassword(password, encodedHash string) (bool, error) {
	pepperedPassword, err := pepperPassword(password)
	if err != nil {
		return false, err
	}

	err = bcrypt.CompareHashAndPassword([]byte(encodedHash), pepperedPassword)
	if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("%w: %v", ErrInvalidPasswordHash, err)
	}
	return true, nil
}

func pepperPassword(password string) ([]byte, error) {
	secret := os.Getenv("HASH_SECRET")
	if secret == "" {
		return nil, ErrHashSecretNotConfigured
	}

	mac := hmac.New(sha512.New384, []byte(secret))
	_, _ = mac.Write([]byte(password))

	// Base64 keeps the HMAC output printable and below bcrypt's 72-byte limit.
	pepperedPassword := base64.RawStdEncoding.EncodeToString(mac.Sum(nil))
	return []byte(pepperedPassword), nil
}
