package main

import (
	"context"
	"flag"
	"net/http"
	"safira/internal/config"
	"safira/internal/db"
	"safira/internal/repository"
	"safira/internal/router"
	"safira/internal/util"
	"time"
)

func main() {
	config.Load()

	port := flag.String("port", ":8080", "port for http server")
	flag.Parse()

	pool, err := db.CreatePool(context.Background())
	if err != nil {
		util.Log(util.Fatal, "cannot to DB: %v", err)
	}
	defer pool.Close()

	repo := repository.NewRepo(pool)

	mux := http.NewServeMux()
	router.Init(mux, repo)
	srv := http.Server{
		Addr: *port,
		Handler: mux,
		ReadTimeout: 5 * time.Second,
		WriteTimeout: 10 * time.Second,	
	}

	util.Log(util.Info, "HTTP server is listening on %s \n", *port)
	err = srv.ListenAndServe()
	if err != nil {
		util.Log(util.Fatal, "failed to start server: %v", err)
	}
}