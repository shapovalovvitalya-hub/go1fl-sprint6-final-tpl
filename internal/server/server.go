package server

import (
	"log"
	"net/http"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/handlers"
)

// Server is an HTTP server with logging
type Server struct {
	Logger *log.Logger
	HTTP   *http.Server
}

// New creates a new Server instance with the provided logger
func New(logger *log.Logger) *Server {
	// create a new ServeMux for routing HTTP requests
	mux := http.NewServeMux()

	// register handlers for the root and upload paths
	mux.HandleFunc("/", handlers.IndexHandler)
	mux.HandleFunc("/upload", handlers.UploadHandler)

	// create the HTTP server
	httpServer := &http.Server{
		Addr:         ":8080",
		Handler:      mux,
		ErrorLog:     logger,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  15 * time.Second,
	}

	return &Server{
		Logger: logger,
		HTTP:   httpServer,
	}
}