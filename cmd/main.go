package main

import (
	"log"
	"net/http"
	//"safira/internal/handler"
)

func main() {
	//http.HandleFunc("/", handler.HelloHandler)

	log.Println("HTTP server running!")
	err := http.ListenAndServe(":9091", nil)
	if err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}