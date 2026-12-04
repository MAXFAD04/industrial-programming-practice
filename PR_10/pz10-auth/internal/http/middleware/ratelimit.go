package middleware

import (
    "math"
    "net"
    "net/http"
    "strconv"
    "sync"
    "time"

    "example.com/pz10-auth/internal/http/respond"
)

type Limiter struct {
    mu sync.Mutex
    hits map[string][]time.Time
    limit int
    window time.Duration
    now func() time.Time
}

func NewLimiter(limit int, window time.Duration, now func() time.Time) *Limiter {
    if now == nil { now = time.Now }
    return &Limiter{hits: map[string][]time.Time{}, limit: limit, window: window, now: now}
}

func (l *Limiter) Allow(key string) (bool, time.Duration) {
    l.mu.Lock()
    defer l.mu.Unlock()
    now := l.now()
    cutoff := now.Add(-l.window)
    kept := make([]time.Time, 0, len(l.hits[key])+1)
    for _, t := range l.hits[key] { if t.After(cutoff) { kept = append(kept, t) } }
    if len(kept) >= l.limit {
        l.hits[key] = kept
        return false, kept[0].Add(l.window).Sub(now)
    }
    l.hits[key] = append(kept, now)
    if len(l.hits) > 10000 {
        for k, v := range l.hits { if len(v) == 0 || !v[len(v)-1].After(cutoff) { delete(l.hits, k) } }
    }
    return true, 0
}

// RateLimit uses the direct peer address only; forwarded headers are not trusted here.
func RateLimit(l *Limiter) func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            key, _, err := net.SplitHostPort(r.RemoteAddr)
            if err != nil { key = r.RemoteAddr }
            if ok, retry := l.Allow(key); !ok {
                seconds := int(math.Ceil(retry.Seconds()))
                if seconds < 1 { seconds = 1 }
                w.Header().Set("Retry-After", strconv.Itoa(seconds))
                respond.Error(w, http.StatusTooManyRequests, "too_many_requests")
                return
            }
            next.ServeHTTP(w, r)
        })
    }
}
