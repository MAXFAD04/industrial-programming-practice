package httpx

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"example.com/notes-api/internal/core"
	"example.com/notes-api/internal/core/service"
	"example.com/notes-api/internal/http/handlers"
	"example.com/notes-api/internal/repo"
)

func newAPI() http.Handler {
	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	return NewRouter(handlers.New(service.New(repo.NewNoteRepoMem(), func() time.Time { return now })))
}
func request(t *testing.T, h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		r.Header.Set("Content-Type", "application/json")
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}
func code(t *testing.T, w *httptest.ResponseRecorder, want int) {
	t.Helper()
	if w.Code != want {
		t.Fatalf("status=%d want=%d body=%s", w.Code, want, w.Body.String())
	}
}
func TestCRUD(t *testing.T) {
	h := newAPI()
	w := request(t, h, "GET", "/api/v1/notes", "")
	code(t, w, 200)
	if strings.TrimSpace(w.Body.String()) != "[]" {
		t.Fatal("empty list must be []")
	}
	w = request(t, h, "POST", "/api/v1/notes", `{"title":"  First  ","content":"Body"}`)
	code(t, w, 201)
	var created core.Note
	if err := json.Unmarshal(w.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	if created.Title != "First" || created.CreatedAt.IsZero() || created.UpdatedAt != nil {
		t.Fatal("bad created note")
	}
	path := "/api/v1/notes/" + strconv.FormatInt(created.ID, 10)
	if w.Header().Get("Location") != path {
		t.Fatal("Location is wrong")
	}
	code(t, request(t, h, "GET", path, ""), 200)
	w = request(t, h, "PATCH", path, `{"content":""}`)
	code(t, w, 200)
	var updated core.Note
	if err := json.Unmarshal(w.Body.Bytes(), &updated); err != nil {
		t.Fatal(err)
	}
	if updated.Title != created.Title || updated.Content != "" || updated.UpdatedAt == nil || !updated.CreatedAt.Equal(created.CreatedAt) {
		t.Fatal("bad partial update")
	}
	w = request(t, h, "DELETE", path, "")
	code(t, w, 204)
	if w.Body.Len() != 0 {
		t.Fatal("204 must have no body")
	}
	code(t, request(t, h, "GET", path, ""), 404)
	code(t, request(t, h, "DELETE", path, ""), 404)
}
func TestInvalidRequests(t *testing.T) {
	h := newAPI()
	for _, tc := range []struct {
		method, path, body string
		want               int
	}{
		{"POST", "/api/v1/notes", `{}`, 400},
		{"POST", "/api/v1/notes", `null`, 400},
		{"POST", "/api/v1/notes", `{"title":"   "}`, 400},
		{"POST", "/api/v1/notes", `{"title":"X","id":999}`, 400},
		{"POST", "/api/v1/notes", `{"title":"X"} {}`, 400},
		{"POST", "/api/v1/notes", `{`, 400},
		{"GET", "/api/v1/notes/abc", "", 400},
		{"GET", "/api/v1/notes/0", "", 400},
		{"GET", "/api/v1/notes/999", "", 404},
		{"PATCH", "/api/v1/notes/1", `{}`, 400},
		{"PATCH", "/api/v1/notes/1", `{"title":""}`, 400},
		{"PUT", "/api/v1/notes/1", `{"title":"X"}`, 405},
	} {
		code(t, request(t, h, tc.method, tc.path, tc.body), tc.want)
	}
	r := httptest.NewRequest("POST", "/api/v1/notes", strings.NewReader(`{"title":"X"}`))
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	code(t, w, 415)
	huge := `{"title":"X","content":"` + strings.Repeat("x", 1<<20) + `"}`
	code(t, request(t, h, "POST", "/api/v1/notes", huge), 413)
}
