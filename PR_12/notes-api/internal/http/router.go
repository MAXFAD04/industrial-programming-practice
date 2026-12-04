package httpx

import (
    "context"
    "net/http"
    "time"

    "github.com/go-chi/chi/v5"
    "github.com/go-chi/chi/v5/middleware"
    httpSwagger "github.com/swaggo/http-swagger/v2"
    _ "example.com/notes-api/docs"
    "example.com/notes-api/internal/http/handlers"
)

func NewRouter(h *handlers.Handler)*chi.Mux{
    r:=chi.NewRouter();r.Use(middleware.RequestID,middleware.Logger,middleware.Recoverer)
    r.Use(func(next http.Handler)http.Handler{return http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){ctx,cancel:=context.WithTimeout(r.Context(),5*time.Second);defer cancel();next.ServeHTTP(w,r.WithContext(ctx))})})
    r.NotFound(func(w http.ResponseWriter,_ *http.Request){handlers.Error(w,404,"not_found")})
    r.MethodNotAllowed(func(w http.ResponseWriter,req *http.Request){
        if req.URL.Path=="/api/v1/notes"{w.Header().Set("Allow","GET, POST")}else{w.Header().Set("Allow","GET, PATCH, DELETE")}
        handlers.Error(w,405,"method_not_allowed")
    })
    r.Get("/docs",func(w http.ResponseWriter,r *http.Request){http.Redirect(w,r,"/docs/index.html",http.StatusTemporaryRedirect)})
    r.Get("/docs/*",httpSwagger.Handler(httpSwagger.URL("/docs/doc.json")))
    r.Get("/api/v1/notes",h.ListNotes);r.Post("/api/v1/notes",h.CreateNote)
    r.Get("/api/v1/notes/{id}",h.GetNote);r.Patch("/api/v1/notes/{id}",h.PatchNote);r.Delete("/api/v1/notes/{id}",h.DeleteNote)
    return r
}
