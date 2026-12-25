package domain

import (
	"fmt"

	"golang.org/x/crypto/bcrypt"
)

type PasswordHash string

func HashPassword(password string) (PasswordHash, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", fmt.Errorf("hashing password: %w", err)
	}
	return PasswordHash(hash), nil
}

func (h PasswordHash) Matches(password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(h), []byte(password)) == nil
}
