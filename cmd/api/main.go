package main

import (
	"flag"
	"net/http"
	"safira/internal/router"
	"safira/internal/util"
	"time"
)

func main() {
	port := flag.String("port", ":8080", "port for http server")
	flag.Parse()

	mux := http.NewServeMux()
	router.Init(mux)
	srv := http.Server{
		Addr: *port,
		Handler: mux,
		ReadTimeout: 5 * time.Second,
		WriteTimeout: 10 * time.Second,	
	}

	util.Log(util.Info, "HTTP server is listening on %s \n", *port)
	err := srv.ListenAndServe()
	if err != nil {
		util.Log(util.Fatal, "failed to start server: %v", err)
	}
}