package main

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"todo-app/queries"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

// govulncheck

// TODO: Add a database to the project and replace it with the temporary in memory slice (pgx)
// TODO: Upgrade to JSON v2 (good opportunity to learn it too)
// TODO: Create your own http.Server to add timeouts

type Services struct {
	queries *queries.Queries
	logger  *slog.Logger
}

func main() {
	err := godotenv.Load()
	if err != nil {
		slog.Error("Error loading .env file")
		os.Exit(1)
	}

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, os.Getenv("DATABASE_URL")) // concurrency safe, good for APIs where we have multiple goroutines at the same time typically...
	if err != nil {
		slog.Error("Failed to connect to database: ", err.Error(), context.Background())
		os.Exit(1)
	}
	defer pool.Close()

	queries := queries.New(pool)
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	// Setup Server
	services := &Services{
		queries: queries,
		logger:  logger,
	}

	mux := http.NewServeMux()

	mux.Handle("GET /", authenticatedMiddleware(http.HandlerFunc(services.handleGetTodos)))
	mux.Handle("POST /", authenticatedMiddleware(http.HandlerFunc(services.handleCreateTodo)))
	mux.Handle("PUT /{id}", authenticatedMiddleware(http.HandlerFunc(services.handleUpdateTodo)))
	mux.Handle("DELETE /{id}", authenticatedMiddleware(http.HandlerFunc(services.handleDeleteTodo)))

	mux.HandleFunc("POST /register", services.handleUserRegister)
	mux.HandleFunc("POST /login", services.handleUserLogin)

	fmt.Println("Ready to accept requests...")
	log.Fatal(http.ListenAndServe("127.0.0.1:8080", mux)) // Using "127.0.0.1" instead of localhost to bypass annoying windows firewall defender (I love windows)
}
