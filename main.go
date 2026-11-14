package main

// TODO: After implementing the API, add a database to it

import (
	"fmt"
	"log"
	"net/http"
)

// TODO: Add JWT creation and handling
// TODO: Add auth middleware for checking if user is authenticated and apply it to the corresponding routes
// TODO: Upgrade to JSON v2 (good opportunity to learn it too)

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /", handleGetTodos)
	mux.HandleFunc("POST /", handleCreateTodo)
	mux.HandleFunc("PUT /{id}", handleUpdateTodo)
	mux.HandleFunc("DELETE /{id}", handleDeleteTodo)

	mux.HandleFunc("POST /register", handleUserRegister)
	mux.HandleFunc("POST /login", handleUserLogin)

	fmt.Println("Ready to accept requests...")
	log.Fatal(http.ListenAndServe("127.0.0.1:8080", mux)) // Using this to bypass annoying windows firewall defender (I love windows)
}
