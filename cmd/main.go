package main

import (
	"context"
	"log"
	"net/http"
	"safira/db"
	"safira/internal/handler"
	"safira/internal/repository"
)

func main() {
	ctx := context.Background()
	pool, err := db.CreatePool(ctx)
	if err != nil {
		log.Fatalf("Cannot connect to DB: %v", err)
	}
	defer pool.Close()
	repo := repository.NewRepo(pool)
	http.HandleFunc("/register",handler.HandlerRegisterUser(repo))

	log.Println("HTTP server running!")
	err = http.ListenAndServe(":9091", nil)
	if err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}