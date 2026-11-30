package router

import (
	"context"
	"net/http"

	"github.com/Gurveer1510/droppod/internal/handler"
	"github.com/Gurveer1510/droppod/internal/signaling"
	"github.com/Gurveer1510/droppod/web"
	"github.com/go-chi/chi/v5"
)

func NewRouter(appCtx context.Context) http.Handler {
	r := chi.NewRouter()

	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFileFS(w, r, web.Assets, "index.html")
	})
	r.Get("/app.js", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFileFS(w, r, web.Assets, "app.js")
	})
	r.Get("/style.css", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFileFS(w, r, web.Assets, "style.css")
	})
	r.Get("/healthz", handler.HealthCheck)

	r.Get("/ws", signaling.NewHandler(appCtx))

	r.NotFound(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte("404 page not found\n"))
	})

	return r
}
