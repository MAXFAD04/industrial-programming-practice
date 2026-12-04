package handlers

import (
    "context"
    "encoding/json"
    "errors"
    "io"
    "log"
    "mime"
    "net/http"
    "strconv"

    "github.com/go-chi/chi/v5"
    "example.com/notes-api/internal/core"
)

type NoteService interface {
    Create(context.Context, core.CreateNote) (core.Note, error)
    List(context.Context) ([]core.Note, error)
    ByID(context.Context, int64) (core.Note, error)
    Patch(context.Context, int64, core.PatchNote) (core.Note, error)
    Delete(context.Context, int64) error
}

type Handler struct { Notes NoteService }

func New(notes NoteService) *Handler { return &Handler{Notes: notes} }

func JSON(w http.ResponseWriter, code int, v any) {
    data, err := json.Marshal(v)
    if err != nil { log.Print("response encoding failed"); code = 500; data = []byte(`{"error":"internal_error"}`) }
    w.Header().Set("Content-Type", "application/json; charset=utf-8")
    w.Header().Set("Cache-Control", "no-store")
    w.WriteHeader(code)
    _, _ = w.Write(append(data, '\n'))
}
func Error(w http.ResponseWriter, code int, msg string) { JSON(w, code, map[string]string{"error":msg}) }

func decode(w http.ResponseWriter, r *http.Request, v any) bool {
    mt, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
    if err != nil || mt != "application/json" { Error(w,415,"application_json_required"); return false }
    r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
    dec := json.NewDecoder(r.Body); dec.DisallowUnknownFields()
    err = dec.Decode(v)
    if err == nil { var extra any; err = dec.Decode(&extra); if errors.Is(err,io.EOF) { return true } }
    var large *http.MaxBytesError
    if errors.As(err,&large) { Error(w,413,"body_too_large") } else { Error(w,400,"invalid_json") }
    return false
}

func parseID(w http.ResponseWriter, r *http.Request) (int64,bool) {
    id, err := strconv.ParseInt(chi.URLParam(r,"id"),10,64)
    if err != nil || id <= 0 { Error(w,400,"bad_id"); return 0,false }
    return id,true
}

func serviceError(w http.ResponseWriter, err error) {
    switch {
    case errors.Is(err,core.ErrNotFound): Error(w,404,"not_found")
    case errors.Is(err,core.ErrValidation): Error(w,400,"invalid_note")
    case errors.Is(err,context.DeadlineExceeded): Error(w,504,"operation_timeout")
    default: log.Printf("note operation failed: %v",err); Error(w,500,"internal_error")
    }
}

func (h *Handler) CreateNote(w http.ResponseWriter, r *http.Request) {
    var in *core.CreateNote
    if !decode(w,r,&in) { return }
    if in == nil { Error(w,400,"object_required"); return }
    n, err := h.Notes.Create(r.Context(),*in)
    if err != nil { serviceError(w,err); return }
    w.Header().Set("Location","/api/v1/notes/"+strconv.FormatInt(n.ID,10))
    JSON(w,201,n)
}

func (h *Handler) ListNotes(w http.ResponseWriter, r *http.Request) {
    items, err := h.Notes.List(r.Context())
    if err != nil { serviceError(w,err); return }
    JSON(w,200,items)
}

func (h *Handler) GetNote(w http.ResponseWriter, r *http.Request) {
    id,ok := parseID(w,r); if !ok { return }
    n,err := h.Notes.ByID(r.Context(),id)
    if err != nil { serviceError(w,err); return }
    JSON(w,200,n)
}

func (h *Handler) PatchNote(w http.ResponseWriter, r *http.Request) {
    id,ok := parseID(w,r); if !ok { return }
    var in *core.PatchNote
    if !decode(w,r,&in) { return }
    if in == nil { Error(w,400,"object_required"); return }
    n,err := h.Notes.Patch(r.Context(),id,*in)
    if err != nil { serviceError(w,err); return }
    JSON(w,200,n)
}

func (h *Handler) DeleteNote(w http.ResponseWriter, r *http.Request) {
    id,ok := parseID(w,r); if !ok { return }
    if err := h.Notes.Delete(r.Context(),id); err != nil { serviceError(w,err); return }
    w.Header().Set("Cache-Control","no-store")
    w.WriteHeader(http.StatusNoContent)
}
