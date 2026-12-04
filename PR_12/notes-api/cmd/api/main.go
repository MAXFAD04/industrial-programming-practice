// Package main runs the educational Notes API.
//
// @title Notes API
// @version 1.0.0
// @description Учебный REST CRUD из ПЗ11 с code-first Swagger-документацией. Данные находятся в памяти и исчезают после рестарта. Пагинации, поиска и авторизации нет.
// @BasePath /api/v1
package main

import (
    "errors"
    "log"
    "net/http"
    "os"
    "time"

    "github.com/swaggo/swag"
    "example.com/notes-api/internal/core/service"
    httpx "example.com/notes-api/internal/http"
    "example.com/notes-api/internal/http/handlers"
    "example.com/notes-api/internal/repo"
)

func run()error{
    // Fail clearly rather than starting Swagger UI with an unregistered spec.
    if _,err:=swag.ReadDoc();err!=nil{return errors.New("documentation is not generated: run scripts/generate-docs.ps1 first")}
    addr:=os.Getenv("APP_ADDR");if addr==""{addr="127.0.0.1:8080"}
    h:=handlers.New(service.New(repo.NewNoteRepoMem()))
    server:=&http.Server{Addr:addr,Handler:httpx.NewRouter(h),ReadHeaderTimeout:5*time.Second,ReadTimeout:10*time.Second,WriteTimeout:15*time.Second}
    log.Printf("API: http://%s/api/v1/notes; Swagger UI: http://%s/docs",addr,addr)
    return server.ListenAndServe()
}
func main(){if err:=run();err!=nil{log.Fatal(err)}}
