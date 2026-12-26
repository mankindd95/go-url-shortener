package main

import (
	"log"
	"net/http"
	"time"

	"shortener/internal/app"
	"shortener/internal/auth"
	"shortener/internal/storage"
)

func main() {
	signer, err := auth.New()
	if err != nil {
		log.Fatal(err)
	}
	server := &http.Server{
		Addr:              ":8080",
		Handler:           app.New(storage.New(), signer, "http://localhost:8080"),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Fatal(server.ListenAndServe())
}
