package httpapi

import (
    "encoding/json"
    "log"
    "net/http"
)

func writeJSON(w http.ResponseWriter, code int, v any) {
    data, err := json.Marshal(v)
    if err != nil {
        log.Printf("marshal response: %v", err)
        code = http.StatusInternalServerError
        data = []byte(`{"error":"internal server error"}`)
    }
    w.Header().Set("Content-Type", "application/json; charset=utf-8")
    w.WriteHeader(code)
    if _, err := w.Write(append(data, '\n')); err != nil { log.Printf("write response: %v", err) }
}
func writeErr(w http.ResponseWriter, code int, msg string) {
    writeJSON(w, code, map[string]string{"error": msg})
}
