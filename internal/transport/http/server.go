package http

import (
	"context"
	"net/http"
)

type HTTPServer struct {
	server *http.Server
}

func NewHTTPServer(handler http.Handler) *HTTPServer {
	return &HTTPServer{
		server: &http.Server{
			Handler: handler,
			Addr:    ":8080",
		},
	}
}

func (s *HTTPServer) Run() error {
	return s.server.ListenAndServe()
}

func (s *HTTPServer) Shutdown(ctx context.Context) error {
	return s.server.Shutdown(ctx)
}
