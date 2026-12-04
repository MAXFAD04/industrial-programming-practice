package utils

import (
	"crypto/rand"
	"encoding/hex"
	"log"
	"net/http"
)

// NewID16 returns 16 hexadecimal characters from 8 random bytes.
func NewID16() (string, error) {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(b[:]), nil
}

func LogRequest(r *http.Request) {
	log.Printf("remote=%s method=%s path=%s request_id=%s",
		r.RemoteAddr, r.Method, r.URL.Path, r.Header.Get("X-Request-Id"))
}

func LogInfo(msg string)  { log.Printf("[INFO] %s", msg) }
func LogError(msg string) { log.Printf("[ERROR] %s", msg) }
