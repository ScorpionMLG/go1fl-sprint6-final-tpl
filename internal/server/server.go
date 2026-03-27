package server

import (
	"log"
	"net/http"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/handlers"
)

// Multiplexer holds logger and HTTP server.
type Multiplexer struct {
	// Logger for server errors.
	Logger *log.Logger `yaml:"logger"`
	// Server with configured timeouts.
	Server *http.Server `yaml:"server"`
}

// Init returns configured Multiplexer (*Multiplexer).
func Init(logger *log.Logger) *Multiplexer {
	mux := http.NewServeMux()
	mux.HandleFunc("/", handlers.IndexHandler)
	mux.HandleFunc("/upload", handlers.UploadHandler)
	server := &http.Server{
		Addr:         ":8080",
		Handler:      mux,
		ErrorLog:     logger,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  15 * time.Second,
	}

	return &Multiplexer{
		Logger: logger,
		Server: server,
	}
}
