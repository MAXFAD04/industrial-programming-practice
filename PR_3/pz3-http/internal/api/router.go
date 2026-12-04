package api

import (
	"example.com/pz3-http/internal/storage"
	"net/http"
)

func NewHandler(store *storage.MemoryStore) http.Handler {
	h := NewHandlers(store)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		JSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("GET /tasks", h.ListTasks)
	mux.HandleFunc("POST /tasks", h.CreateTask)
	mux.HandleFunc("GET /tasks/", h.GetTask)
	mux.HandleFunc("PATCH /tasks/", h.PatchTask)
	mux.HandleFunc("DELETE /tasks/", h.DeleteTask)
	return Logging(CORS(mux))
}
