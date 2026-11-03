package capstone

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
)

// IdentityResolver represents a trusted authentication boundary. An unverified
// tenant header must never be used as its production implementation.
type IdentityResolver func(*http.Request) (string, error)

func Handler(s *Service, identity IdentityResolver) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health/live", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusNoContent) })
	mux.HandleFunc("GET /health/ready", func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		ready := !s.closed && s.ctx.Err() == nil
		s.mu.Unlock()
		if !ready {
			http.Error(w, "draining", http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("GET /devices/{id}", func(w http.ResponseWriter, r *http.Request) {
		if identity == nil {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		tenant, err := identity(r)
		if err != nil || tenant == "" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		id := r.PathValue("id")
		if len(id) > 128 || strings.TrimSpace(id) == "" {
			http.Error(w, "invalid id", http.StatusBadRequest)
			return
		}
		d, err := s.Get(r.Context(), tenant, id)
		if err != nil {
			status := http.StatusBadGateway
			switch {
			case errors.Is(err, ErrNotFound):
				status = http.StatusNotFound
			case errors.Is(err, ErrClosed):
				status = http.StatusServiceUnavailable
			case errors.Is(err, context.DeadlineExceeded):
				status = http.StatusGatewayTimeout
			case errors.Is(err, context.Canceled):
				if r.Context().Err() != nil {
					return
				}
				status = http.StatusServiceUnavailable
			}
			http.Error(w, http.StatusText(status), status)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store") // Shared HTTP caches lack our tenant scope.
		_ = json.NewEncoder(w).Encode(d)            // A socket write error cannot be repaired by a second response.
	})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Include private errors too; a cookie-authenticated 404 must not be
		// cached by an intermediary that does not understand tenant identity.
		w.Header().Set("Cache-Control", "no-store")
		mux.ServeHTTP(w, r)
	})
}
