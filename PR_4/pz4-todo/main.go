package main

import (
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"example.com/pz4-todo/internal/task"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8081"
	}
	if n, err := strconv.Atoi(port); err != nil || n < 1 || n > 65535 {
		log.Fatal("PORT must be an integer from 1 to 65535")
	}
	server := &http.Server{
		Addr:              ":" + port,
		Handler:           newRouter(task.NewRepo()),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("listening on %s", server.Addr)
	log.Fatal(server.ListenAndServe())
}
