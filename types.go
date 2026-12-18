package main

import (
	"uuid"

	"github.com/golang-jwt/jwt/v5"
)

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
type GetTodosDto struct {
	Page   int32
	Limit  int32
	UserId uuid.UUID
}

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
	Message string `json:"message"`
}

func (err *APIError) Error() string {
	return err.Message
}

// Auth-related Types
type TokenDto struct {
	Token string `json:"token"`
}

type UserClaims struct {
	UserId string `json:"userId"`
	jwt.RegisteredClaims
}
