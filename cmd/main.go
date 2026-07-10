package main

import (
	"context"
	"log"
	"net/http"
	"safira/config"
	"safira/internal/db"
	"safira/internal/handler"
	"safira/internal/middleware"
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

	http.HandleFunc("/register", middleware.MethodOnly(http.MethodPost, handler.HandlerRegisterUser(repo)))
	http.HandleFunc("/login", middleware.MethodOnly(http.MethodPost, handler.HandlerLoginUser(repo)))

	log.Println("HTTP server running!")
	err = http.ListenAndServe(config.LoadEnv("PORT"), nil)
	if err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}