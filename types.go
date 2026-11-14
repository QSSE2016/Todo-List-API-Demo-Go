package main

import "fmt"

// Database-Specific
type Todo struct {
	Id          string `json:"id"`
	UserId      string `json:"userId"`
	Title       string `json:"title"`
	Description string `json:"description"`
}

type User struct {
	Id           string
	Name         string
	Email        string
	PasswordHash string
}

// API-Specific
type CreateUpdateTodoDto struct {
	Title       string `json:"title,omitempty"`
	Description string `json:"description,omitempty"`
}

type TodoDto struct {
	Id          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
}

type PaginatedTodoList struct {
	Data  []Todo `json:"data"`
	Page  int    `json:"page"`
	Limit int    `json:"limit"`
	Total int    `json:"total"`
}

type RegisterUserDto struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginUserDto struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type APIError struct {
	Status  int
	Message string
}

func (err APIError) Error() string {
	return fmt.Sprintf("API Error - Status: %d, Message: %s", err.Status, err.Message)
}

// Auth-related Types
type TokenDto struct {
	Token string `json:"token"`
}
