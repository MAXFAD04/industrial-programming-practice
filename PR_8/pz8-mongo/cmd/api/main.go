package main

import (
    "context"
    "errors"
    "log"
    "net/http"
    "os"
    "time"

    "github.com/go-chi/chi/v5"
    "github.com/go-chi/chi/v5/middleware"
    "github.com/joho/godotenv"
    "example.com/pz8-mongo/internal/db"
    "example.com/pz8-mongo/internal/notes"
)

func run()error{
    if err:=godotenv.Load();err!=nil && !errors.Is(err,os.ErrNotExist){return err}
    name:=os.Getenv("MONGO_DB");if name==""{name="pz8"}
    deps,err:=db.ConnectMongo(context.Background(),os.Getenv("MONGO_URI"),name);if err!=nil{return err}
    defer func(){ctx,cancel:=context.WithTimeout(context.Background(),3*time.Second);defer cancel();_ = deps.Client.Disconnect(ctx)}()
    ctx,cancel:=context.WithTimeout(context.Background(),10*time.Second)
    repo,err:=notes.NewRepo(ctx,deps.Database);cancel();if err!=nil{return err}
    r:=chi.NewRouter();r.Use(middleware.RequestID);r.Use(middleware.Logger);r.Use(middleware.Recoverer)
    r.Get("/health",func(w http.ResponseWriter,r *http.Request){w.Header().Set("Content-Type","application/json");_,_=w.Write([]byte(`{"status":"ok"}`))})
    r.Mount("/api/v1/notes",notes.NewHandler(repo).Routes())
    addr:=os.Getenv("HTTP_ADDR");if addr==""{addr="127.0.0.1:8080"}
    server:=&http.Server{Addr:addr,Handler:r,ReadHeaderTimeout:5*time.Second}
    log.Printf("Connected: database=%s; indexes ready; listening on %s",name,addr)
    return server.ListenAndServe()
}
func main(){if err:=run();err!=nil{log.Fatal(err)}}
