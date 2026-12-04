package main

import (
    "context"
    "errors"
    "log"
    "net/http"
    "os"
    "strconv"
    "time"

    "example.com/pz6-gorm/internal/db"
    "example.com/pz6-gorm/internal/httpapi"
    "example.com/pz6-gorm/internal/models"
)

func run() error {
    d, pool, err := db.Connect(os.Getenv("DB_DSN"))
    if err != nil { return err }
    defer pool.Close()
    ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
    err = d.WithContext(ctx).AutoMigrate(&models.User{}, &models.Note{}, &models.Tag{})
    cancel()
    if err != nil { return err }
    log.Print("AutoMigrate completed: users, notes, tags, note_tags")
    port := os.Getenv("PORT")
    if port == "" { port = "8080" }
    if n, err := strconv.Atoi(port); err != nil || n < 1 || n > 65535 {
        return errors.New("PORT must be an integer from 1 to 65535")
    }
    server := &http.Server{Addr: ":"+port, Handler: httpapi.BuildRouter(d), ReadHeaderTimeout: 5*time.Second}
    log.Printf("listening on %s", server.Addr)
    return server.ListenAndServe()
}
func main() { if err := run(); err != nil { log.Fatal(err) } }
