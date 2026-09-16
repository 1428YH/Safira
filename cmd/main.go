package main

import (
	"context"
	"flag"
	"log"
	"net/http"
	"safira/internal/db"
	"safira/internal/handler"
	"safira/internal/repository"
	"time"
)

func main() {
	port := flag.String("port", ":8080", "port to run the server on")
	flag.Parse()

	pool, err := db.CreatePool(context.Background())
	if err != nil {
		log.Fatalf("cannot connect to DB: %v", err)
	}
	defer pool.Close()
	repo := repository.NewRepo(pool)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /register", handler.HandlerRegisterUser(repo))
	mux.HandleFunc("POST /login", handler.HandlerLoginUser(repo))

	srv := &http.Server{
		Addr: *port,
		Handler: mux,
		ReadTimeout: 5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout: 15 * time.Second,
	}

	log.Printf("HTTP server running! \n Port: (%s) \n", *port)
	err = srv.ListenAndServe()
	if err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}