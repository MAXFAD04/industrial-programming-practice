package main

import (
    "context"
    "errors"
    "log"
    "net/http"
    "os"
    "os/signal"
    "time"

    "example.com/notes-api/internal/core/service"
    httpx "example.com/notes-api/internal/http"
    "example.com/notes-api/internal/http/handlers"
    "example.com/notes-api/internal/repo"
)

func run() error {
    addr := os.Getenv("APP_ADDR")
    if addr == "" { addr = "127.0.0.1:8080" }
    storage := repo.NewNoteRepoMem()
    notes := service.New(storage,nil)
    server := &http.Server{
        Addr:addr,Handler:httpx.NewRouter(handlers.New(notes)),
        ReadHeaderTimeout:5*time.Second,ReadTimeout:10*time.Second,WriteTimeout:15*time.Second,
    }
    ctx,stop := signal.NotifyContext(context.Background(),os.Interrupt); defer stop()
    errs := make(chan error,1)
    go func(){errs <- server.ListenAndServe()}()
    log.Printf("listening on http://%s; in-memory storage",addr)
    select {
    case err := <-errs:
        if errors.Is(err,http.ErrServerClosed){return nil};return err
    case <-ctx.Done():
        shutdown,cancel := context.WithTimeout(context.Background(),5*time.Second); defer cancel()
        if err := server.Shutdown(shutdown);err != nil { _ = server.Close();return err }
        return nil
    }
}

func main(){if err := run();err != nil {log.Fatal(err)}}
