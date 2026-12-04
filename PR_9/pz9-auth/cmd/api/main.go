package main

import (
    "context"
    "log"
    "net/http"
    "time"

    "github.com/go-chi/chi/v5"
    "github.com/go-chi/chi/v5/middleware"
    "example.com/pz9-auth/internal/http/handlers"
    "example.com/pz9-auth/internal/platform/config"
    "example.com/pz9-auth/internal/repo"
)

func run()error{
    cfg,err:=config.Load();if err!=nil{return err}
    d,pool,err:=repo.Open(context.Background(),cfg.DBDSN);if err!=nil{return err};defer pool.Close()
    users:=repo.NewUserRepo(d)
    ctx,cancel:=context.WithTimeout(context.Background(),15*time.Second);err=users.AutoMigrate(ctx);cancel();if err!=nil{return err}
    auth,err:=handlers.New(users,cfg.BcryptCost);if err!=nil{return err}
    r:=chi.NewRouter();r.Use(middleware.RequestID);r.Use(middleware.Recoverer)
    r.Post("/auth/register",auth.Register);r.Post("/auth/login",auth.Login)
    r.Get("/health",func(w http.ResponseWriter,r *http.Request){_,_=w.Write([]byte("OK"))})
    server:=&http.Server{Addr:cfg.Addr,Handler:r,ReadHeaderTimeout:5*time.Second,ReadTimeout:10*time.Second,WriteTimeout:30*time.Second}
    log.Printf("Migration ready; listening on %s; bcrypt cost=%d",cfg.Addr,cfg.BcryptCost)
    return server.ListenAndServe()
}
func main(){if err:=run();err!=nil{log.Fatal(err)}}
