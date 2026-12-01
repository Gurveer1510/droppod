package signaling

import (
	"context"
	"net/http"
	"sync"
)

type Server struct {
	ctx    context.Context
	cancel context.CancelFunc

	mu       sync.Mutex
	stopping bool
	wg       sync.WaitGroup
	done     chan struct{}
}

func NewServer(parent context.Context) *Server {
	s := &Server{}
	ctx, cancel := context.WithCancel(parent)
	s.ctx = ctx
	s.cancel = cancel
	s.done = make(chan struct{})
	return s
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	if s.stopping || s.ctx.Err() != nil {
		s.mu.Unlock()
		http.Error(w, "server is stopping", http.StatusServiceUnavailable)
		return
	}
	s.wg.Add(1)
	s.mu.Unlock()

	defer s.wg.Done()

	NewHandler(s.ctx).ServeHTTP(w, r)
}

func (s *Server) Shutdown(ctx context.Context) error {
	s.mu.Lock()

	if !s.stopping {
		s.stopping = true
		s.cancel()

		go func() {
			s.wg.Wait()
			close(s.done)
		}()
	}
	s.mu.Unlock()

	select {
	case <-s.done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
