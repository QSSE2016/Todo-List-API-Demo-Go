package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// API Helpers
func encodeJSON[T any](w http.ResponseWriter, status int, v T) error {
	w.WriteHeader(status)
	w.Header().Add("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(v); err != nil {
		return APIError{Status: http.StatusBadRequest, Message: fmt.Sprintf("Failed to encode JSON: %s", err)}
	}

	return nil
}

func decodeJSON[T any](r *http.Request) (T, error) {
	var v T
	if err := json.NewDecoder(r.Body).Decode(&v); err != nil {
		return v, APIError{Status: http.StatusBadRequest, Message: fmt.Sprintf("Failed to decode JSON: %s", err)}
	}

	return v, nil
}

func toTodoDto(todo Todo) TodoDto {
	return TodoDto{
		Id:          todo.Id,
		Title:       todo.Title,
		Description: todo.Description,
	}
}

func toTodoDtoSlice(todoSlice []Todo) []TodoDto {
	result := make([]TodoDto, len(todoSlice))
	for i, v := range todoSlice {
		result[i] = toTodoDto(v)
	}

	return result
}
