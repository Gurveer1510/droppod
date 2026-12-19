package router

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"

	"github.com/Gurveer1510/droppod/internal/handler"
	"github.com/Gurveer1510/droppod/web"
)

type Policy struct {
	File  int `json:"file"`
	Batch int `json:"batch"`
	Files int `json:"files"`
}

func DefaultPolicy() Policy { return Policy{100 * 1048576, 500 * 1048576, 20} }
func PolicyFromEnv() (Policy, error) {
	p := DefaultPolicy()
	for key, v := range map[string]struct {
		dst *int
		max int
	}{"MAX_FILE_BYTES": {&p.File, 100 * 1048576}, "MAX_BATCH_BYTES": {&p.Batch, 500 * 1048576}, "MAX_FILES": {&p.Files, 20}} {
		if raw := os.Getenv(key); raw != "" {
			n, e := strconv.Atoi(raw)
			if e != nil || n < 1 || n > v.max {
				return p, fmt.Errorf("invalid %s", key)
			}
			*v.dst = n
		}
	}
	if p.Batch < p.File {
		return p, fmt.Errorf("MAX_BATCH_BYTES must cover MAX_FILE_BYTES")
	}
	return p, nil
}
func NewRouter(ws http.Handler) http.Handler { return WithPolicy(ws, DefaultPolicy()) }
func WithPolicy(ws http.Handler, policy Policy) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", handler.HealthCheck)
	mux.Handle("GET /ws", ws)
	mux.HandleFunc("GET /config.json", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		json.NewEncoder(w).Encode(policy)
	})
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(r.URL.Path, "/")
		if name == "" {
			name = "index.html"
		}
		if strings.Contains(name, "..") || strings.Contains(name, "\\") || strings.HasSuffix(name, "_test.js") || strings.Contains(name, "tests/") {
			http.NotFound(w, r)
			return
		}
		file, e := web.Assets.Open(name)
		if e != nil {
			http.NotFound(w, r)
			return
		}
		file.Close()
		w.Header().Set("Cache-Control", "no-cache")
		if name == "drift.webmanifest" {
			w.Header().Set("Content-Type", "application/manifest+json")
		}
		http.ServeFileFS(w, r, web.Assets, name)
	})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'self'; worker-src 'self'; manifest-src 'self'; style-src 'self'; connect-src 'self'; img-src 'self' data:; base-uri 'none'; form-action 'self'; frame-ancestors 'none'; object-src 'none'")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		mux.ServeHTTP(w, r)
	})
}
