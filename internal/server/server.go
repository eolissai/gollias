package server

import (
	"net/http"

	"github.com/eolissai/gollias/internal/httpx"
)

type Server struct {
	mux *http.ServeMux
}

func New() *Server {
	s := &Server{
		mux: http.NewServeMux(),
	}

	s.routes()
	return s
}

func (s *Server) routes() {
	s.mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		httpx.SendSuccess(w, map[string]string{"status": "ok"})
	})
}

func (s *Server) Handler() *http.ServeMux {
	return s.mux
}
