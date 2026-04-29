package server

import (
	"log"
	"net/http"
	"os"
)

type Server struct {
	httpServer *http.Server
}

func NewServer(handler http.Handler) *Server {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	return &Server{
		httpServer: &http.Server{
			Addr:    ":" + port,
			Handler: handler, 
		},
	}
}
func (s *Server) Run() error {
	log.Printf("Сервер запускается на порту %s...", s.httpServer.Addr)
	return s.httpServer.ListenAndServe()
}