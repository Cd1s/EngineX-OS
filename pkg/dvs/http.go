package dvs

import (
	_ "embed"
	"encoding/json"
	"io"
	"net/http"
	"time"
)

//go:embed scope.html
var demo string

// ServeHTTP is a read-only diagnostic surface. Mount ONLY behind the existing
// console's auth/anti-relay boundary, or bind it to a local lab listener.
func (s *Scope) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET")
		w.WriteHeader(405)
		return
	}
	switch r.URL.Path {
	case "/", "":
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'unsafe-inline'; connect-src 'self'; style-src 'unsafe-inline'; frame-ancestors 'none'")
		_, _ = io.WriteString(w, demo)
	case "/snapshot":
		w.Header().Set("Content-Type", "application/json")
		select {
		case s.httpReaders <- struct{}{}:
			defer func() { <-s.httpReaders }()
		default:
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = io.WriteString(w, `{"version":1,"mode":"busy"}`)
			return
		}
		i, v := s.borrow()
		if v != nil {
			defer s.release(i)
		}
		if v == nil || time.Since(v.published) > 250*time.Millisecond {
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = io.WriteString(w, `{"version":1,"mode":"offline"}`)
			return
		}
		_ = json.NewEncoder(w).Encode(v)
	default:
		http.NotFound(w, r)
	}
}
