package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestWorkAndPprof(t *testing.T) {
	for _, mode := range []string{"slow", "fast"} {
		h := New(Config{Mode: mode, N: 10})
		for _, tc := range []struct{ path, contains string }{{"/work", "55"}, {"/debug/pprof/", "heap"}, {"/debug/pprof/goroutine?debug=1", "goroutine profile"}} {
			w := httptest.NewRecorder()
			h.ServeHTTP(w, httptest.NewRequest("GET", tc.path, nil))
			if w.Code != 200 || !strings.Contains(w.Body.String(), tc.contains) {
				t.Fatalf("%s %s: %d %s", mode, tc.path, w.Code, w.Body.String())
			}
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/work", nil))
		if w.Code != 405 {
			t.Fatal("POST should be 405")
		}
	}
}
