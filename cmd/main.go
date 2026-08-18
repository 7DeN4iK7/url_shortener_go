package main

import (
	"net/http"

	"log"

	"github.com/7DeN4iK7/url_shortener_go/internal/config"
	"github.com/7DeN4iK7/url_shortener_go/internal/url"
)

func main() {
	cfg, err := config.New()
	if err != nil {
		log.Fatal("Error loading env: ", err)
	}

	repository, err := url.NewRepository(cfg.PostgresCfg)
	if err != nil {
		log.Fatal("Error connecting database: ", err)
	}
	defer repository.Close()

	service := url.NewService(repository)
	handler := url.NewHandler(service)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /shorten", handler.Shorten())
	mux.HandleFunc("GET /{short}", handler.RedirectByShort())

	server := http.Server{
		Addr:              cfg.ServerCfg.Addr,
		Handler:           mux,
		ReadTimeout:       cfg.ServerCfg.ReadTimeout,
		ReadHeaderTimeout: cfg.ServerCfg.ReadHeaderTimeout,
		WriteTimeout:      cfg.ServerCfg.WriteTimeout,
		IdleTimeout:       cfg.ServerCfg.IdleTimeout,
	}

	log.Println("Starting server...")

	if err := server.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}
