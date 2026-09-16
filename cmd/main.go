package main

import (
	"context"
	"log"
	"net/http"
	"safira/config"
	"safira/internal/db"
	"safira/internal/handler"
	"safira/internal/repository"
)

func main() {
	ctx := context.Background()
	pool, err := db.CreatePool(ctx)
	if err != nil {
		log.Fatalf("cannot connect to DB: %v", err)
	}
	defer pool.Close()
	repo := repository.NewRepo(pool)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /register", handler.HandlerRegisterUser(repo))
	mux.HandleFunc("POST /login", handler.HandlerLoginUser(repo))

	log.Println("HTTP server running!")
	err = http.ListenAndServe(config.LoadEnv("PORT"), nil)
	if err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}