package router

import (
    "net/http"
    "time"

    "github.com/go-chi/chi/v5"
    chimw "github.com/go-chi/chi/v5/middleware"
    "golang.org/x/crypto/bcrypt"

    "example.com/pz10-auth/internal/core"
    "example.com/pz10-auth/internal/http/handlers"
    "example.com/pz10-auth/internal/http/middleware"
    "example.com/pz10-auth/internal/http/respond"
    "example.com/pz10-auth/internal/platform/config"
    "example.com/pz10-auth/internal/platform/jwt"
    "example.com/pz10-auth/internal/repo"
)

type Deps struct {
    Users core.Users
    JWT *jwt.Manager
    Store *core.RefreshStore
    Limiter *middleware.Limiter
}

func Build(cfg config.Config) http.Handler {
    manager := jwt.NewManager(cfg.JWTSecret, cfg.AccessTTL, cfg.RefreshTTL)
    return New(Deps{
        Users: repo.NewUserMem(bcrypt.DefaultCost),
        JWT: manager,
        Store: core.NewRefreshStore(cfg.RefreshTTL, nil),
        Limiter: middleware.NewLimiter(5, 5*time.Minute, nil),
    })
}

func New(d Deps) http.Handler {
    r := chi.NewRouter()
    r.Use(chimw.RequestID, chimw.Recoverer, chimw.Logger)
    r.NotFound(func(w http.ResponseWriter, _ *http.Request) { respond.Error(w, 404, "not_found") })
    r.MethodNotAllowed(func(w http.ResponseWriter, _ *http.Request) { respond.Error(w, 405, "method_not_allowed") })
    h := handlers.New(core.NewService(d.Users, d.JWT, d.Store))
    r.Get("/health", func(w http.ResponseWriter, _ *http.Request) { respond.JSON(w, 200, map[string]string{"status": "ok"}) })
    r.With(middleware.RateLimit(d.Limiter)).Post("/api/v1/login", h.Login)
    r.Post("/api/v1/refresh", h.Refresh)
    r.Group(func(p chi.Router) {
        p.Use(middleware.AuthN(d.JWT), middleware.AuthZRoles("admin", "user"))
        p.Get("/api/v1/me", h.Me)
        p.Get("/api/v1/users/{id}", h.GetUser)
    })
    r.Group(func(a chi.Router) {
        a.Use(middleware.AuthN(d.JWT), middleware.AuthZRoles("admin"))
        a.Get("/api/v1/admin/stats", h.AdminStats)
    })
    return r
}
