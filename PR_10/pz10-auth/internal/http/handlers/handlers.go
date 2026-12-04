package handlers

import (
    "encoding/json"
    "errors"
    "io"
    "log"
    "mime"
    "net/http"
    "strconv"

    "github.com/go-chi/chi/v5"

    "example.com/pz10-auth/internal/core"
    "example.com/pz10-auth/internal/http/middleware"
    "example.com/pz10-auth/internal/http/respond"
)

type Handler struct{ svc *core.Service }

func New(svc *core.Service) *Handler { return &Handler{svc: svc} }

func decode(w http.ResponseWriter, r *http.Request, dst any) bool {
    mt, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
    if err != nil || mt != "application/json" { respond.Error(w, 400, "application_json_required"); return false }
    r.Body = http.MaxBytesReader(w, r.Body, 8<<10)
    dec := json.NewDecoder(r.Body)
    dec.DisallowUnknownFields()
    err = dec.Decode(dst)
    if err == nil {
        var extra any
        err = dec.Decode(&extra)
        if errors.Is(err, io.EOF) { return true }
    }
    var large *http.MaxBytesError
    if errors.As(err, &large) { respond.Error(w, 413, "body_too_large") } else { respond.Error(w, 400, "invalid_json") }
    return false
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
    var in *struct {
        Email string `json:"email"`
        Password string `json:"password"`
    }
    if !decode(w, r, &in) { return }
    if in == nil || in.Email == "" || in.Password == "" { respond.Error(w, 400, "email_and_password_required"); return }
    pair, err := h.svc.Login(in.Email, in.Password)
    if errors.Is(err, core.ErrInvalidCredentials) { respond.Unauthorized(w, "invalid_credentials"); return }
    if err != nil { log.Printf("login failed: %v", err); respond.Error(w, 500, "token_error"); return }
    respond.JSON(w, 200, pair)
}

func (h *Handler) Refresh(w http.ResponseWriter, r *http.Request) {
    var in *struct{ RefreshToken string `json:"refresh_token"` }
    if !decode(w, r, &in) { return }
    if in == nil || in.RefreshToken == "" { respond.Error(w, 400, "refresh_token_required"); return }
    pair, err := h.svc.Refresh(in.RefreshToken)
    if errors.Is(err, core.ErrInvalidToken) { respond.Unauthorized(w, "invalid_refresh_token"); return }
    if err != nil { log.Printf("refresh failed: %v", err); respond.Error(w, 500, "token_error"); return }
    respond.JSON(w, 200, pair)
}

func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
    claims, ok := middleware.FromContext(r.Context())
    if !ok { respond.Unauthorized(w, "unauthorized"); return }
    id, err := claims.UserID()
    if err != nil { respond.Unauthorized(w, "unauthorized"); return }
    respond.JSON(w, 200, map[string]any{"id": id, "email": claims.Email, "role": claims.Role})
}

func (h *Handler) AdminStats(w http.ResponseWriter, r *http.Request) {
    respond.JSON(w, 200, map[string]any{"users": h.svc.Users().Count(), "version": "1.0"})
}

// GetUser demonstrates ABAC: admin can read any user; user can read only own id.
func (h *Handler) GetUser(w http.ResponseWriter, r *http.Request) {
    claims, ok := middleware.FromContext(r.Context())
    if !ok { respond.Unauthorized(w, "unauthorized"); return }
    sub, err := claims.UserID()
    if err != nil { respond.Unauthorized(w, "unauthorized"); return }
    id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
    if err != nil || id <= 0 { respond.Error(w, 400, "bad_id"); return }
    if claims.Role != "admin" && id != sub { respond.Error(w, 403, "forbidden"); return }
    u, found := h.svc.Users().ByID(id)
    if !found { respond.Error(w, 404, "not_found"); return }
    respond.JSON(w, 200, map[string]any{"id": u.ID, "email": u.Email, "role": u.Role})
}
