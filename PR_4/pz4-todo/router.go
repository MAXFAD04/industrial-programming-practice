package main

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"

	"example.com/pz4-todo/internal/task"
	myMW "example.com/pz4-todo/pkg/middleware"
)

func newRouter(repo *task.Repo) http.Handler {
	h := task.NewHandler(repo)
	r := chi.NewRouter()
	r.Use(chimw.RequestID)
	r.Use(chimw.Recoverer)
	r.Use(myMW.Logger)
	r.Use(myMW.SimpleCORS)

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = w.Write([]byte("OK"))
	})
	r.Route("/api", func(api chi.Router) {
		api.Mount("/tasks", h.Routes())
	})
	// Extra task: versioned API with separate router instances.
	r.Route("/api/v1", func(api chi.Router) {
		api.Mount("/tasks", h.Routes())
	})
	return r
}
