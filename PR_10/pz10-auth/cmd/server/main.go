package main

import (
    "log"
    "net/http"
    "time"

    router "example.com/pz10-auth/internal/http"
    "example.com/pz10-auth/internal/platform/config"
)

func run() error {
    cfg, err := config.Load()
    if err != nil { return err }
    server := &http.Server{
        Addr: cfg.Addr, Handler: router.Build(cfg),
        ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 15 * time.Second,
    }
    log.Printf("listening on http://%s; access TTL=%s; refresh TTL=%s", cfg.Addr, cfg.AccessTTL, cfg.RefreshTTL)
    return server.ListenAndServe()
}

func main() { if err := run(); err != nil { log.Fatal(err) } }
