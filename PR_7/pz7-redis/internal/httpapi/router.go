package httpapi

import (
    "context"
    "encoding/json"
    "errors"
    "fmt"
    "log"
    "net/http"
    "strconv"
    "strings"
    "time"

    "example.com/pz7-redis/internal/cache"
)

type Store interface {
    Set(context.Context, string, string, time.Duration) error
    Get(context.Context, string) (string, error)
    TTL(context.Context, string) (int64, error)
}

type API struct { store Store; ttl time.Duration }

func NewHandler(store Store, ttl time.Duration) http.Handler {
    a := &API{store: store, ttl: ttl}
    mux := http.NewServeMux()
    // GET /set is retained solely for compatibility with the assignment.
    mux.HandleFunc("GET /set", a.set)
    mux.HandleFunc("GET /get", a.get)
    mux.HandleFunc("GET /ttl", a.ttlHandler)
    mux.HandleFunc("GET /data", a.data)
    mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
        _, _ = fmt.Fprintln(w, "OK")
    })
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Cache-Control", "no-store")
        w.Header().Set("Content-Type", "text/plain; charset=utf-8")
        ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
        defer cancel()
        mux.ServeHTTP(w, r.WithContext(ctx))
    })
}

func keyFrom(w http.ResponseWriter, r *http.Request) (string, bool) {
    key := strings.TrimSpace(r.URL.Query().Get("key"))
    if key == "" { http.Error(w, "key required", http.StatusBadRequest); return "", false }
    return key, true
}

func (a *API) set(w http.ResponseWriter, r *http.Request) {
    key, ok := keyFrom(w, r)
    if !ok { return }
    value := r.URL.Query().Get("value")
    if value == "" { http.Error(w, "value required", 400); return }
    if err := a.store.Set(r.Context(), "kv:"+key, value, a.ttl); err != nil {
        log.Printf("Redis SET: %v", err)
        http.Error(w, "Redis unavailable or command failed", 503); return
    }
    _, _ = fmt.Fprintf(w, "OK: %s=%s (TTL %s)\n", key, value, a.ttl)
}

func (a *API) get(w http.ResponseWriter, r *http.Request) {
    key, ok := keyFrom(w, r)
    if !ok { return }
    value, err := a.store.Get(r.Context(), "kv:"+key)
    if errors.Is(err, cache.ErrMiss) { http.Error(w, "key not found", 404); return }
    if err != nil {
        log.Printf("Redis GET: %v", err)
        http.Error(w, "Redis unavailable or command failed", 503); return
    }
    _, _ = fmt.Fprintf(w, "VALUE: %s=%s\n", key, value)
}

func (a *API) ttlHandler(w http.ResponseWriter, r *http.Request) {
    key, ok := keyFrom(w, r)
    if !ok { return }
    ttl, err := a.store.TTL(r.Context(), "kv:"+key)
    if err != nil { log.Printf("Redis TTL: %v", err); http.Error(w, "Redis unavailable or command failed", 503); return }
    switch ttl {
    case -2: _, _ = fmt.Fprintf(w, "TTL for %s: -2 (key does not exist)\n", key)
    case -1: _, _ = fmt.Fprintf(w, "TTL for %s: -1 (no expiration)\n", key)
    default: _, _ = fmt.Fprintf(w, "TTL for %s: %ds\n", key, ttl)
    }
}

func (a *API) data(w http.ResponseWriter, r *http.Request) {
    start := time.Now()
    const key = "demo:expensive"
    value, err := a.store.Get(r.Context(), key)
    source := "cache"
    if err != nil {
        source = "backend"
        if !errors.Is(err, cache.ErrMiss) { source = "backend-bypass"; log.Printf("cache bypass: %v", err) }
        // Demonstration backend only: not PostgreSQL and not measured DB speed.
        select {
        case <-time.After(300*time.Millisecond):
        case <-r.Context().Done(): http.Error(w, "request timeout", 504); return
        }
        value = "generated-"+strconv.FormatInt(time.Now().UnixNano(), 10)
        if err := a.store.Set(r.Context(), key, value, a.ttl); err != nil { log.Printf("cache fill failed: %v", err) }
    }
    w.Header().Set("Content-Type", "application/json; charset=utf-8")
    _ = json.NewEncoder(w).Encode(struct {
        Value string `json:"value"`
        Source string `json:"source"`
        ElapsedMS float64 `json:"elapsed_ms"`
    }{value, source, float64(time.Since(start).Microseconds())/1000})
}
