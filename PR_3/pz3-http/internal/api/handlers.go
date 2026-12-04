package api

import (
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"example.com/pz3-http/internal/storage"
)

type Handlers struct{ Store *storage.MemoryStore }

func NewHandlers(s *storage.MemoryStore) *Handlers { return &Handlers{Store: s} }

func (h *Handlers) ListTasks(w http.ResponseWriter, r *http.Request) {
	tasks := h.Store.List()
	q := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("q")))
	if q != "" {
		filtered := make([]storage.Task, 0)
		for _, t := range tasks {
			if strings.Contains(strings.ToLower(t.Title), q) {
				filtered = append(filtered, t)
			}
		}
		tasks = filtered
	}
	JSON(w, http.StatusOK, tasks)
}

// decodeJSON accepts exactly one JSON value, with a 1 MiB body limit.
func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/json" {
		BadRequest(w, "Content-Type must be application/json")
		return false
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	defer r.Body.Close()
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	err = dec.Decode(dst)
	if err == nil {
		var extra any
		err = dec.Decode(&extra)
		if errors.Is(err, io.EOF) {
			return true
		}
		if err == nil {
			err = errors.New("multiple JSON values")
		}
	}
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		JSON(w, http.StatusRequestEntityTooLarge, ErrorResponse{Error: "body exceeds 1 MiB"})
	} else {
		BadRequest(w, "invalid JSON body")
	}
	return false
}

type createTaskRequest struct {
	Title string `json:"title"`
}

func (h *Handlers) CreateTask(w http.ResponseWriter, r *http.Request) {
	var req *createTaskRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	if req == nil {
		BadRequest(w, "JSON object is required")
		return
	}
	req.Title = strings.TrimSpace(req.Title)
	if req.Title == "" {
		BadRequest(w, "title is required")
		return
	}
	n := utf8.RuneCountInString(req.Title)
	if n < 3 || n > 140 {
		JSON(w, http.StatusUnprocessableEntity, ErrorResponse{Error: "title length must be 3..140 characters"})
		return
	}
	t := h.Store.Create(req.Title)
	w.Header().Set("Location", "/tasks/"+strconv.FormatInt(t.ID, 10))
	JSON(w, http.StatusCreated, t)
}

func taskID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/tasks/"), "/")
	if len(parts) != 1 || parts[0] == "" {
		NotFound(w, "invalid path")
		return 0, false
	}
	id, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil || id <= 0 {
		BadRequest(w, "invalid id")
		return 0, false
	}
	return id, true
}

func storeError(w http.ResponseWriter, err error) {
	if errors.Is(err, storage.ErrNotFound) {
		NotFound(w, "task not found")
		return
	}
	Internal(w, "unexpected error")
}

func (h *Handlers) GetTask(w http.ResponseWriter, r *http.Request) {
	id, ok := taskID(w, r)
	if !ok {
		return
	}
	t, err := h.Store.Get(id)
	if err != nil {
		storeError(w, err)
		return
	}
	JSON(w, http.StatusOK, t)
}

type patchTaskRequest struct {
	Done *bool `json:"done"`
}

func (h *Handlers) PatchTask(w http.ResponseWriter, r *http.Request) {
	id, ok := taskID(w, r)
	if !ok {
		return
	}
	var req *patchTaskRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	if req == nil || req.Done == nil {
		BadRequest(w, "done boolean is required")
		return
	}
	t, err := h.Store.SetDone(id, *req.Done)
	if err != nil {
		storeError(w, err)
		return
	}
	JSON(w, http.StatusOK, t)
}

func (h *Handlers) DeleteTask(w http.ResponseWriter, r *http.Request) {
	id, ok := taskID(w, r)
	if !ok {
		return
	}
	if err := h.Store.Delete(id); err != nil {
		storeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
