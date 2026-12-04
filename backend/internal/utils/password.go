package utils

import (
	"errors"

	"golang.org/x/crypto/bcrypt"
)

// HashPassword hashes a plaintext password using bcrypt with the default cost.
func HashPassword(password string) (string, error) {
	if password == "" {
		return "", errors.New("password cannot be empty")
	}
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(bytes), nil
}

// VerifyPassword compares a bcrypt hash with a plaintext password.
func VerifyPassword(hash string, password string) error {
	if hash == "" || password == "" {
		return errors.New("hash and password are required")
	}
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
}
