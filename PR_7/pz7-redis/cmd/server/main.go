package main

import (
    "context"
    "errors"
    "log"
    "net/http"
    "os"
    "strconv"
    "time"

    "example.com/pz7-redis/internal/cache"
    "example.com/pz7-redis/internal/httpapi"
)

func run() error {
    addr := os.Getenv("REDIS_ADDR")
    if addr == "" { addr = "127.0.0.1:6379" }
    port := os.Getenv("PORT")
    if port == "" { port = "8080" }
    if n, err := strconv.Atoi(port); err != nil || n < 1 || n > 65535 { return errors.New("invalid PORT") }
    c := cache.New(addr, os.Getenv("REDIS_PASSWORD"), "pz7:")
    defer c.Close()
    ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
    err := c.Ping(ctx)
    cancel()
    if err != nil { return err }
    log.Printf("Connected to Redis at %s", addr)
    server := &http.Server{
        Addr: "127.0.0.1:"+port,
        Handler: httpapi.NewHandler(c, 10*time.Second),
        ReadHeaderTimeout: 5*time.Second,
    }
    log.Printf("Listening on http://%s", server.Addr)
    return server.ListenAndServe()
}
func main() { if err := run(); err != nil { log.Fatal(err) } }
