package server

import (
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/handlers"
)

type Server struct {
	logger     *log.Logger
	httpServer *http.Server
}

func (s *Server) ListenAndServe() error {
	if (s == nil) || (s.httpServer == nil) {
		return errors.New("http server is nil")
	}

	return s.httpServer.ListenAndServe()
}

func New(logger *log.Logger) *Server {
	mux := http.NewServeMux()

	mux.HandleFunc("/", handlers.GetMain)
	mux.HandleFunc("/upload", handlers.PostUpload)

	srv := &http.Server{
		Addr:         ":8080",
		Handler:      mux,
		ErrorLog:     logger,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  15 * time.Second,
	}

	return &Server{logger: logger, httpServer: srv}
}
