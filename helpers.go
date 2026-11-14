package main

import (
	"encoding/json"
	"net/http"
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
