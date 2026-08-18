package main

import (
	"net/http"

	"log"

	"github.com/7DeN4iK7/url_shortener_go/internal/config"
)

func main() {
	config, err := config.New()
	if err != nil {
		log.Fatal("Error loading env: ", err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/hello", hello)

	server := http.Server{
		Addr:              config.Addr,
		Handler:           mux,
		ReadTimeout:       config.ReadTimeout,
		ReadHeaderTimeout: config.ReadHeaderTimeout,
		WriteTimeout:      config.WriteTimeout,
		IdleTimeout:       config.IdleTimeout,
	}

	if err := server.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}

func hello(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("hello"))
}
