package main

import (
	"fmt"
	"log"
	"net/http"
)

// govulncheck

// TODO: Add a database to the project and replace it with the temporary in memory slice (pgx)
// TODO: Upgrade to JSON v2 (good opportunity to learn it too)
// TODO: Create your own http.Server to add timeouts

func main() {
	mux := http.NewServeMux()

	mux.Handle("GET /", authenticatedMiddleware(http.HandlerFunc(handleGetTodos)))
	mux.Handle("POST /", authenticatedMiddleware(http.HandlerFunc(handleCreateTodo)))
	mux.Handle("PUT /{id}", authenticatedMiddleware(http.HandlerFunc(handleUpdateTodo)))
	mux.Handle("DELETE /{id}", authenticatedMiddleware(http.HandlerFunc(handleDeleteTodo)))

	mux.HandleFunc("POST /register", handleUserRegister)
	mux.HandleFunc("POST /login", handleUserLogin)

	fmt.Println("Ready to accept requests...")
	log.Fatal(http.ListenAndServe("127.0.0.1:8080", mux)) // Using this to bypass annoying windows firewall defender (I love windows)
}
