package httpapi

import (
    "time"
    "github.com/go-chi/chi/v5"
    "github.com/go-chi/chi/v5/middleware"
    "gorm.io/gorm"
)

func BuildRouter(d *gorm.DB) *chi.Mux {
    r := chi.NewRouter()
    r.Use(middleware.RequestID)
    r.Use(middleware.Logger)
    r.Use(middleware.Recoverer)
    r.Use(middleware.Timeout(5*time.Second))
    h := NewHandlers(d)
    r.Get("/health", h.Health)
    r.Post("/users", h.CreateUser)
    r.Post("/notes", h.CreateNote)
    r.Get("/notes/{id}", h.GetNoteByID)
    return r
}
