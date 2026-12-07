// Package main runs the educational Notes API.
//
// @title Notes API
// @version 1.0.0
// @description Учебный REST CRUD из ПЗ11 с code-first Swagger-документацией. Данные находятся в памяти и исчезают после рестарта. Пагинации, поиска и авторизации нет.
// @BasePath /api/v1
package main

import (
    "context"
    "errors"
    "log"
    "net"
    "net/http"
    "os"
    "time"

    "example.com/notes-api/internal/benchapi"
    "example.com/notes-api/internal/core/service"
    httpx "example.com/notes-api/internal/http"
    "example.com/notes-api/internal/http/handlers"
    "example.com/notes-api/internal/platform/postgres"
    "example.com/notes-api/internal/repo"

    "github.com/swaggo/swag"
)

func run()error{
    // Fail clearly rather than starting Swagger UI with an unregistered spec.
    if _,err:=swag.ReadDoc();err!=nil{return errors.New("documentation is not generated: run scripts/generate-docs.ps1 first")}
    addr:=os.Getenv("APP_ADDR");if addr==""{addr="127.0.0.1:8080"}
    host, _, parseErr := net.SplitHostPort(addr)
    if parseErr != nil { return parseErr }
    ip := net.ParseIP(host)
    if ip == nil || !ip.IsLoopback() {
        return errors.New("lab server must use a loopback IP such as 127.0.0.1:8080")
    }
    pool, err := postgres.Open(context.Background())
    if err != nil { return err }
    defer pool.Close()
    storage := repo.NewNoteRepoPG(pool)
    h := handlers.New(service.New(storage))
    router := httpx.NewRouter(h)
    benchapi.Mount(router, storage, pool)
    server:=&http.Server{Addr:addr,Handler:router,ReadHeaderTimeout:5*time.Second,ReadTimeout:10*time.Second,WriteTimeout:15*time.Second}
    log.Printf("API: http://%s/api/v1/notes; Swagger UI: http://%s/docs",addr,addr)
    return server.ListenAndServe()
}
func main(){if err:=run();err!=nil{log.Fatal(err)}}
