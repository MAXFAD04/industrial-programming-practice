package app

import (
    "fmt"
    "net/http"
    "time"
    "example.com/myapp/internal/app/handlers"
    "example.com/myapp/utils"
)

func withRequestID(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        id := r.Header.Get("X-Request-Id")
        if id == "" {
            var err error
            id, err = utils.NewID16()
            if err != nil {
                utils.LogError("request ID: " + err.Error())
                utils.WriteErr(w, http.StatusInternalServerError, "request_id_generation_failed")
                return
            }
        }
        
        r.Header.Set("X-Request-Id", id)
        w.Header().Set("X-Request-Id", id)
        utils.LogRequest(r)
        next.ServeHTTP(w, r)
    })
}

func NewHandler() http.Handler {
    mux := http.NewServeMux()
    mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
        if r.URL.Path != "/" {
            utils.WriteErr(w, http.StatusNotFound, "not_found")
            return
        }
        w.Header().Set("Content-Type", "text/plain; charset=utf-8")
        if _, err := fmt.Fprintln(w, "Hello, Go project structure!"); err != nil {
            utils.LogError("response write: " + err.Error())
        }
    })
    mux.HandleFunc("/ping", handlers.Ping)
    mux.HandleFunc("/fail", func(w http.ResponseWriter, r *http.Request) {
        utils.WriteErr(w, http.StatusBadRequest, "bad_request_example")
    })
    return withRequestID(mux)
}

func Run() error {
    server := &http.Server{
        Addr: ":8081",
        Handler: NewHandler(),
        ReadHeaderTimeout: 5 * time.Second,
    }
    utils.LogInfo("Server is starting on :8081")
    return server.ListenAndServe()
}
