package respond

import (
    "encoding/json"
    "log"
    "net/http"
)

func JSON(w http.ResponseWriter, code int, v any) {
    data, err := json.Marshal(v)
    if err != nil {
        log.Printf("encode response: %v", err)
        code = http.StatusInternalServerError
        data = []byte(`{"error":"internal_error"}`)
    }
    h := w.Header()
    h.Set("Content-Type", "application/json; charset=utf-8")
    h.Set("Cache-Control", "no-store")
    h.Set("Pragma", "no-cache")
    w.WriteHeader(code)
    _, _ = w.Write(append(data, '\n'))
}

func Error(w http.ResponseWriter, code int, msg string) {
    JSON(w, code, map[string]string{"error": msg})
}

func Unauthorized(w http.ResponseWriter, msg string) {
    w.Header().Set("WWW-Authenticate", "Bearer")
    Error(w, http.StatusUnauthorized, msg)
}
