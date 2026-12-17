package main

import (
	"fmt"
	"net/http"
	"slices"
	"uuid"
)

var database []Todo = []Todo{
	{Id: "1", UserId: "user2", Title: "Test Task 1", Description: "This is test task 1."},
	{Id: "2", UserId: "user2", Title: "Test Task 2", Description: "This is test task 2, hello there."},
}

var users []User = []User{
	{Id: "user2", Name: "John Doe", Email: "johndoe@gmail.com", PasswordHash: "12312daijshbdsjdb123hvb12"},
}

// Todos
func (s *Services) handleGetTodos(w http.ResponseWriter, r *http.Request) {
	claims := r.Context().Value(CLAIMS_CONTEXT_KEY).(*UserClaims)
	query := r.URL.Query()
	page := query.Get("page")
	limit := query.Get("limit")

	todos := slices.DeleteFunc(database, func(e Todo) bool {
		return claims.UserId != e.UserId
	})

	if page != "" {
		// TODO: After adding in the DB, use this
	}

	if limit != "" {
		// TODO: After adding in the DB, use this
	}

	EncodeJSON(w, http.StatusOK, toTodoDtoSlice(todos))
}

func (s *Services) handleCreateTodo(w http.ResponseWriter, r *http.Request) {
	createTodo, err := DecodeJSON[CreateUpdateTodoDto](r)
	if err != nil {
		EncodeJSON(w, http.StatusBadRequest, err)
		return
	}

	claims := r.Context().Value(CLAIMS_CONTEXT_KEY).(*UserClaims)

	todo := Todo{
		Id:          uuid.New().String(),
		UserId:      claims.UserId,
		Title:       createTodo.Title,
		Description: createTodo.Description,
	}

	database = append(database, todo)
	EncodeJSON(w, http.StatusCreated, toTodoDto(todo))
}

func (s *Services) handleUpdateTodo(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	claims := r.Context().Value(CLAIMS_CONTEXT_KEY).(*UserClaims)

	i := slices.IndexFunc(database, func(e Todo) bool {
		return e.Id == id && claims.UserId == e.UserId
	})

	if i < 0 {
		EncodeJSON(w, http.StatusBadRequest, APIError{Message: fmt.Sprintf("Could not find todo item with ID: %s", id)})
		return
	}

	updateTodo, err := DecodeJSON[CreateUpdateTodoDto](r)
	if err != nil {
		EncodeJSON(w, http.StatusBadRequest, err)
		return
	}

	database[i].Title = updateTodo.Title
	database[i].Description = updateTodo.Description

	EncodeJSON(w, http.StatusOK, toTodoDto(database[i]))
}

func (s *Services) handleDeleteTodo(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	claims := r.Context().Value(CLAIMS_CONTEXT_KEY).(*UserClaims)

	prevLen := len(database)
	database = slices.DeleteFunc(database, func(e Todo) bool {
		return e.Id == id && claims.UserId == e.UserId
	})

	if len(database) == prevLen {
		EncodeJSON(w, http.StatusBadRequest, APIError{Message: fmt.Sprintf("Could not find todo item with ID: %s", id)})
		return
	}

	EncodeJSON(w, http.StatusNoContent, "")
}

// User
func (s *Services) handleUserRegister(w http.ResponseWriter, r *http.Request) {
	registerData, err := DecodeJSON[RegisterUserDto](r)
	if err != nil {
		EncodeJSON(w, http.StatusBadRequest, NewAPIError(err))
		return
	}

	hash, err := HashPassword(registerData.Password)
	if err != nil {
		EncodeJSON(w, http.StatusInternalServerError, NewAPIError(err))
		return
	}

	newUser := User{
		Id:           uuid.New().String(),
		Name:         registerData.Name,
		Email:        registerData.Email,
		PasswordHash: hash,
	}
	users = append(users, newUser)

	token, err := buildJWT(newUser)
	if err != nil {
		EncodeJSON(w, http.StatusInternalServerError, NewAPIError(err))
		return
	}

	EncodeJSON(w, http.StatusCreated, TokenDto{Token: token})
}

func (s *Services) handleUserLogin(w http.ResponseWriter, r *http.Request) {
	loginData, err := DecodeJSON[LoginUserDto](r)
	if err != nil {
		EncodeJSON(w, http.StatusBadRequest, NewAPIError(err))
		return
	}

	i := slices.IndexFunc(users, func(e User) bool {
		return e.Email == loginData.Email
	})

	if i < 0 {
		EncodeJSON(w, http.StatusUnauthorized, "Invalid credentials, please try again.")
		return
	}

	success, err := VerifyPassword(users[i].PasswordHash, loginData.Password)
	if err != nil {
		EncodeJSON(w, http.StatusInternalServerError, "Internal Server Error")
		return
	}

	if !success {
		EncodeJSON(w, http.StatusUnauthorized, "Invalid credentials, please try again.")
		return
	}

	token, err := buildJWT(users[i])
	if err != nil {
		EncodeJSON(w, http.StatusInternalServerError, NewAPIError(err))
		return
	}

	EncodeJSON(w, http.StatusOK, TokenDto{Token: token})
}
