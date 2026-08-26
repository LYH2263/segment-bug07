package console

import (
	"context"
	"net/http"
	"time"
)

// Server hosts the segment management UI.
type Server struct {
	h    *Handlers
	addr string
	srv  *http.Server
}

// NewServer creates a console server.
func NewServer(store Store, addr string) *Server {
	h := NewHandlers(store)
	mux := http.NewServeMux()
	h.Register(mux)
	return &Server{
		h:    h,
		addr: addr,
		srv:  &http.Server{Addr: addr, Handler: mux, ReadHeaderTimeout: 5 * time.Second},
	}
}

// Start listens until ctx is canceled.
func (s *Server) Start(ctx context.Context) error {
	go func() {
		<-ctx.Done()
		sh, _ := context.WithTimeout(context.Background(), 3*time.Second)
		_ = s.srv.Shutdown(sh)
	}()
	err := s.srv.ListenAndServe()
	if err == http.ErrServerClosed {
		return ctx.Err()
	}
	return err
}
