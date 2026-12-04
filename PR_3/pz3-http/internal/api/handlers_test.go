package api

import (
	"encoding/json"
	"example.com/pz3-http/internal/storage"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func request(h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		r.Header.Set("Content-Type", "application/json; charset=utf-8")
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}
func assertCode(t *testing.T, w *httptest.ResponseRecorder, code int) {
	t.Helper()
	if w.Code != code {
		t.Fatalf("want %d, got %d: %s", code, w.Code, w.Body.String())
	}
}

func TestHealthAndEmptyList(t *testing.T) {
	h := NewHandler(storage.NewMemoryStore())
	w := request(h, "GET", "/health", "")
	assertCode(t, w, 200)
	if w.Header().Get("Content-Type") != "application/json; charset=utf-8" {
		t.Fatal("Content-Type")
	}
	if strings.TrimSpace(w.Body.String()) != `{"status":"ok"}` {
		t.Fatal(w.Body.String())
	}
	w = request(h, "GET", "/tasks", "")
	assertCode(t, w, 200)
	if strings.TrimSpace(w.Body.String()) != "[]" {
		t.Fatal(w.Body.String())
	}
}

func TestTaskLifecycle(t *testing.T) {
	h := NewHandler(storage.NewMemoryStore())
	w := request(h, "POST", "/tasks", `{"title":"Купить молоко"}`)
	assertCode(t, w, 201)
	var task storage.Task
	if err := json.Unmarshal(w.Body.Bytes(), &task); err != nil {
		t.Fatal(err)
	}
	if task.ID != 1 || task.Done || task.Title != "Купить молоко" {
		t.Fatal(task)
	}
	if w.Header().Get("Location") != "/tasks/1" {
		t.Fatal("Location")
	}
	assertCode(t, request(h, "GET", "/tasks/1", ""), 200)
	w = request(h, "GET", "/tasks?q=%D0%9C%D0%9E%D0%9B%D0%9E%D0%9A%D0%9E", "")
	assertCode(t, w, 200)
	var list []storage.Task
	if err := json.Unmarshal(w.Body.Bytes(), &list); err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 {
		t.Fatal("filter failed")
	}
	w = request(h, "PATCH", "/tasks/1", `{"done":true}`)
	assertCode(t, w, 200)
	if err := json.Unmarshal(w.Body.Bytes(), &task); err != nil {
		t.Fatal(err)
	}
	if !task.Done {
		t.Fatal("done not updated")
	}
	assertCode(t, request(h, "PATCH", "/tasks/1", `{"done":false}`), 200)
	w = request(h, "DELETE", "/tasks/1", "")
	assertCode(t, w, 204)
	if w.Body.Len() != 0 {
		t.Fatal("204 has body")
	}
	assertCode(t, request(h, "GET", "/tasks/1", ""), 404)
}

func TestBadInputs(t *testing.T) {
	h := NewHandler(storage.NewMemoryStore())
	for _, tc := range []struct {
		method, path, body string
		code               int
	}{
		{"POST", "/tasks", `{}`, 400},
		{"POST", "/tasks", `{"title":"   "}`, 400},
		{"POST", "/tasks", `{"title":"аб"}`, 422},
		{"POST", "/tasks", `{"title":"` + strings.Repeat("я", 141) + `"}`, 422},
		{"POST", "/tasks", `{"title":`, 400},
		{"POST", "/tasks", `null`, 400},
		{"POST", "/tasks", `{"title":"valid","extra":1}`, 400},
		{"POST", "/tasks", `{"title":"valid"} {}`, 400},
		{"GET", "/tasks/abc", "", 400},
		{"GET", "/tasks/0", "", 400},
		{"GET", "/tasks/9999", "", 404},
		{"GET", "/tasks/1/extra", "", 404},
		{"PATCH", "/tasks/1", `{}`, 400},
		{"PATCH", "/tasks/1", `{"done":null}`, 400},
		{"PATCH", "/tasks/9999", `{"done":true}`, 404},
		{"DELETE", "/tasks/9999", "", 404},
		{"PUT", "/tasks", "", 405},
		{"POST", "/tasks", "", 400},
	} {
		t.Run(tc.method+tc.path+tc.body, func(t *testing.T) {
			assertCode(t, request(h, tc.method, tc.path, tc.body), tc.code)
		})
	}
	r := httptest.NewRequest("POST", "/tasks", strings.NewReader(`{"title":"valid"}`))
	r.Header.Set("Content-Type", "text/plain")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	assertCode(t, w, 400)
}

func TestCORS(t *testing.T) {
	h := NewHandler(storage.NewMemoryStore())
	w := request(h, "OPTIONS", "/tasks/1", "")
	assertCode(t, w, 204)
	if w.Header().Get("Access-Control-Allow-Origin") != "*" {
		t.Fatal("CORS origin")
	}
	if !strings.Contains(w.Header().Get("Access-Control-Allow-Methods"), "PATCH") {
		t.Fatal("CORS methods")
	}
}
