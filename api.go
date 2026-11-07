package main

import (
	"fmt"
	"math/rand/v2"
	"net/http"
	"slices"
	"strconv"
)

var database []Todo = []Todo{
	{Id: "1", UserId: "2", Title: "Test Task 1", Description: "This is test task 1."},
	{Id: "2", UserId: "2", Title: "Test Task 2", Description: "This is test task 2, hello there."},
}

var users []User = []User{
	{Id: "2", Name: "John Doe", Email: "johndoe@gmail.com", PasswordHash: "12312daijshbdsjdb123hvb12"},
}

// Todos
func handleGetTodos(w http.ResponseWriter, r *http.Request) {
	encodeJSON(w, http.StatusOK, toTodoDtoSlice(database))
}

func handleCreateTodo(w http.ResponseWriter, r *http.Request) {
	createTodo, err := decodeJSON[CreateUpdateTodoDto](r)
	if err != nil {
		encodeJSON(w, http.StatusBadRequest, err)
		return
	}

	todo := Todo{
		Id:          strconv.Itoa(rand.IntN(100)),
		UserId:      "2",
		Title:       createTodo.Title,
		Description: createTodo.Description,
	}

	database = append(database, todo)
	encodeJSON(w, http.StatusCreated, toTodoDto(todo))
}

func handleUpdateTodo(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	i := slices.IndexFunc(database, func(e Todo) bool {
		return e.Id == id
	})

	if i < 0 {
		encodeJSON(w, http.StatusBadRequest, APIError{Status: http.StatusBadRequest, Message: fmt.Sprintf("Could not find todo item with ID: %s", id)})
	}

	updateTodo, err := decodeJSON[CreateUpdateTodoDto](r)
	if err != nil {
		encodeJSON(w, http.StatusBadRequest, err)
		return
	}

	database[i].Title = updateTodo.Title
	database[i].Description = updateTodo.Description

	encodeJSON(w, http.StatusOK, toTodoDto(database[i]))
}

func handleDeleteTodo(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	database = slices.DeleteFunc(database, func(e Todo) bool {
		return e.Id == id
	})

	encodeJSON(w, http.StatusNoContent, Todo{})
}

// User
func handleUserRegister(w http.ResponseWriter, r *http.Request) {
	registerData, err := decodeJSON[RegisterUserDto](r)
	if err != nil {
		encodeJSON(w, http.StatusBadRequest, err)
	}

	newUser := User{
		Id:           strconv.Itoa(rand.IntN(100)),
		Name:         registerData.Name,
		Email:        registerData.Email,
		PasswordHash: registerData.Password,
	}
	users = append(users, newUser)

	// Generate token and return it

	encodeJSON(w, http.StatusCreated, registerData)
}

func handleUserLogin(w http.ResponseWriter, r *http.Request) {
	loginData, err := decodeJSON[LoginUserDto](r)
	if err != nil {
		encodeJSON(w, http.StatusBadRequest, err)
	}

	i := slices.IndexFunc(users, func(e User) bool {
		return e.Email == loginData.Email
	})

	// TODO: Write proper hashing and verification helpers for this
	if i < 0 || users[i].PasswordHash != loginData.Password {
		encodeJSON(w, http.StatusUnauthorized, APIError{Status: http.StatusUnauthorized, Message: "Invalid credentials, please try again."})
		return
	}

	// Generate token and return it
	encodeJSON(w, http.StatusOK, loginData)
}
