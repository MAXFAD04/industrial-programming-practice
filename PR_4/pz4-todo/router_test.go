package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"example.com/pz4-todo/internal/task"
)

func do(h http.Handler, method, path, body string) *httptest.ResponseRecorder {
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
		t.Fatalf("want %d got %d: %s", want, w.Code, w.Body.String())
	}
}

func TestHealth(t *testing.T) {
	w := do(newRouter(task.NewRepo()), "GET", "/health", "")
	code(t, w, 200)
	if w.Body.String() != "OK" {
		t.Fatal(w.Body.String())
	}
	if w.Header().Get("X-Request-Id") == "" {
		t.Fatal("missing request id")
	}
}

func TestCRUDBothPrefixes(t *testing.T) {
	h := newRouter(task.NewRepo())
	w := do(h, "POST", "/api/tasks", `{"title":"Выучить chi"}`)
	code(t, w, 201)
	var created task.Task
	if err := json.Unmarshal(w.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	if created.ID != 1 || created.Done {
		t.Fatal(created)
	}
	code(t, do(h, "GET", "/api/tasks/1", ""), 200)
	code(t, do(h, "GET", "/api/v1/tasks/1", ""), 200)
	w = do(h, "PUT", "/api/tasks/1", `{"title":"Выучить chi глубже","done":true}`)
	code(t, w, 200)
	var updated task.Task
	if err := json.Unmarshal(w.Body.Bytes(), &updated); err != nil {
		t.Fatal(err)
	}
	if !updated.Done || updated.Title != "Выучить chi глубже" {
		t.Fatal(updated)
	}
	w = do(h, "DELETE", "/api/tasks/1", "")
	code(t, w, 204)
	if w.Body.Len() != 0 {
		t.Fatal("204 with body")
	}
	code(t, do(h, "GET", "/api/tasks/1", ""), 404)
}

func TestListFilterPagination(t *testing.T) {
	h := newRouter(task.NewRepo())
	for _, title := range []string{"first task", "second task", "third task"} {
		code(t, do(h, "POST", "/api/tasks", `{"title":"`+title+`"}`), 201)
	}
	code(t, do(h, "PUT", "/api/tasks/2", `{"title":"second task","done":true}`), 200)
	w := do(h, "GET", "/api/tasks?page=2&limit=2", "")
	code(t, w, 200)
	var page []task.Task
	if err := json.Unmarshal(w.Body.Bytes(), &page); err != nil {
		t.Fatal(err)
	}
	if len(page) != 1 || page[0].ID != 3 || w.Header().Get("X-Total-Count") != "3" {
		t.Fatal(page)
	}
	w = do(h, "GET", "/api/tasks?done=true", "")
	code(t, w, 200)
	if err := json.Unmarshal(w.Body.Bytes(), &page); err != nil {
		t.Fatal(err)
	}
	if len(page) != 1 || page[0].ID != 2 {
		t.Fatal(page)
	}
	w = do(h, "GET", "/api/tasks?page=99", "")
	code(t, w, 200)
	if strings.TrimSpace(w.Body.String()) != "[]" {
		t.Fatal(w.Body.String())
	}
}

func TestErrors(t *testing.T) {
	h := newRouter(task.NewRepo())
	for _, tc := range []struct {
		m, p, b string
		want    int
	}{
		{"POST", "/api/tasks", `{}`, 400},
		{"POST", "/api/tasks", `{"title":"  "}`, 400},
		{"POST", "/api/tasks", `{"title":"ab"}`, 422},
		{"POST", "/api/tasks", `{"title":"` + strings.Repeat("я", 101) + `"}`, 422},
		{"POST", "/api/tasks", `{"title":`, 400},
		{"POST", "/api/tasks", `null`, 400},
		{"POST", "/api/tasks", `{"title":"valid","x":1}`, 400},
		{"PUT", "/api/tasks/1", `{"title":"valid"}`, 400},
		{"PUT", "/api/tasks/9999", `{"title":"valid","done":false}`, 404},
		{"GET", "/api/tasks/abc", "", 400},
		{"GET", "/api/tasks/0", "", 400},
		{"GET", "/api/tasks/9999", "", 404},
		{"DELETE", "/api/tasks/9999", "", 404},
		{"GET", "/api/tasks?done=maybe", "", 400},
		{"GET", "/api/tasks?limit=0", "", 400},
		{"GET", "/api/tasks?page=abc", "", 400},
		{"PATCH", "/api/tasks/1", `{}`, 405},
		{"OPTIONS", "/api/tasks", "", 204},
	} {
		t.Run(tc.m+tc.p, func(t *testing.T) { code(t, do(h, tc.m, tc.p, tc.b), tc.want) })
	}
	r := httptest.NewRequest("POST", "/api/tasks", strings.NewReader(`{"title":"valid"}`))
	r.Header.Set("Content-Type", "text/plain")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	code(t, w, 400)
}
