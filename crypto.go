package main

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/argon2"
)

// This blog post explains a lot of the things in here (but makes it overly complicated), as well as general information about hashing and password safety:
// https://dev.to/nesniv/how-to-implement-argon2-for-secure-password-hashing-in-go-54ec

const (
	ITERATIONS = 2
	MEMORY     = 64 * 1024 // 64MB
	THREADS    = 4
	KEY_LENGTH = 32

	JWT_TEMPORARY_SECRET = "MY-SECRET-VALUE"
	JWT_DURATION_MINUTES = 30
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
func buildJWT(user User) (string, error) {
	claims := jwt.RegisteredClaims{
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(JWT_DURATION_MINUTES * time.Minute)),
		IssuedAt:  jwt.NewNumericDate(time.Now()),
		Subject:   user.Id,
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	str, err := token.SignedString([]byte(JWT_TEMPORARY_SECRET))
	if err != nil {
		return "", errors.New("Failed to create JWT")
	}
	return str, nil
}

func parseJWT(rawToken string) (jwt.MapClaims, error) {
	token, err := jwt.Parse(rawToken, func(token *jwt.Token) (any, error) {
		return JWT_TEMPORARY_SECRET, nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}))

	if err != nil {
		return nil, fmt.Errorf("Failed to parse given token: %s", rawToken)
	}

	if claims, ok := token.Claims.(jwt.MapClaims); ok {
		return claims, nil
	} else {
		return nil, fmt.Errorf("Invalid claims format or structure")
	}
}
