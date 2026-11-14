package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// API Helpers
func EncodeJSON[T any](w http.ResponseWriter, status int, v T) error {
	w.WriteHeader(status)
	w.Header().Add("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(v); err != nil {
		return APIError{Status: http.StatusBadRequest, Message: fmt.Sprintf("Failed to encode JSON: %s", err)}
	}

	return nil
}

func DecodeJSON[T any](r *http.Request) (T, error) {
	var v T
	if err := json.NewDecoder(r.Body).Decode(&v); err != nil {
		return v, APIError{Status: http.StatusBadRequest, Message: fmt.Sprintf("Failed to decode JSON: %s", err)}
	}

	return v, nil
}

// I completely forgot, i don't think we are using cookies here lol
// func SetCookie(w http.ResponseWriter, r *http.Request, value string) {
// 	cookie := http.Cookie{
// 		Name:     "app_access_token",
// 		Value:    value,
// 		MaxAge:   3600,
// 		Path:     "/",
// 		HttpOnly: true,
// 		Secure:   false, // set to true for HTTPS only
// 	}

// 	http.SetCookie(w, &cookie)
// }

// func GetCookie(w http.ResponseWriter, r *http.Request) http.Cookie {
// 	cookie, err := r.Cookie("app_access_token")
// 	if err != nil {
// 		// TODO: Do something idk
// 	}
// 	return *cookie
// }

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
