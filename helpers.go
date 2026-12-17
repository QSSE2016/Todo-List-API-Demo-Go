package main

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/jackc/pgx/v5/pgtype"
)

// API Helpers
func EncodeJSON[T any](w http.ResponseWriter, status int, v T) error {
	w.Header().Add("Content-Type", "application/json")
	w.WriteHeader(status)

	return json.NewEncoder(w).Encode(v)
}

func DecodeJSON[T any](r *http.Request) (T, error) {
	var v T

	err := json.NewDecoder(r.Body).Decode(&v)
	return v, err
}

func NewAPIError(err error) *APIError {
	return &APIError{
		Message: err.Error(),
	}
}

func convertToUUID(value string) (pgtype.UUID, error) {
	var userId pgtype.UUID
	if err := userId.Scan(value); err != nil {
		return userId, err
	}

	return userId, nil
}

func parseInt32(value string, fallback int32) (int32, error) {
	if value == "" {
		return fallback, nil
	}

	num, err := strconv.ParseInt(value, 10, 32)
	if err != nil {
		return 0, err
	}

	return int32(num), nil
}
