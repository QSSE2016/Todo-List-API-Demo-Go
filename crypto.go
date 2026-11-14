package main

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"
)

// This blog post explains a lot of the things in here (but makes it overly complicated), as well as general information about hashing and password safety:
// https://dev.to/nesniv/how-to-implement-argon2-for-secure-password-hashing-in-go-54ec

const (
	ITERATIONS = 2
	MEMORY     = 64 * 1024 // 64MB
	THREADS    = 4
	KEY_LENGTH = 32
)

// Password stuff
func HashPassword(password string) (string, error) {
	salt := make([]byte, 16)

	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("Failed to generate salt: %w", err)
	}

	hash := argon2.IDKey(
		[]byte(password),
		salt,
		ITERATIONS,
		MEMORY,
		THREADS,
		KEY_LENGTH,
	)

	encodedSalt := base64.RawStdEncoding.EncodeToString(salt)
	encodedHash := base64.RawStdEncoding.EncodeToString(hash)

	return encodedSalt + ":" + encodedHash, nil
}

func VerifyPassword(hashedPassword string, password string) (bool, error) {
	parts := strings.Split(hashedPassword, ":")
	if len(parts) != 2 {
		return false, errors.New("Invalid password format")
	}

	salt, err := base64.RawStdEncoding.DecodeString(parts[0])
	if err != nil {
		return false, errors.New("Invalid encoding")
	}

	expected, err := base64.RawStdEncoding.DecodeString(parts[1])
	if err != nil {
		return false, errors.New("Invalid encoding")
	}

	actual := argon2.IDKey(
		[]byte(password),
		salt,
		ITERATIONS,
		MEMORY,
		THREADS,
		uint32(len(expected)),
	)

	return subtle.ConstantTimeCompare(expected, actual) == 1, nil // constant time to avoid timing attacks
}

// JWT
