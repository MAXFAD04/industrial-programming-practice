package core

import (
    "sync"
    "time"
)

// RefreshStore is an in-memory blacklist of consumed refresh ids and revoked families.
// It is intentionally lost on restart; use a shared persistent store in production.
type RefreshStore struct {
    mu sync.Mutex
    used map[string]time.Time
    families map[string]time.Time
    familyTTL time.Duration
    now func() time.Time
}

func NewRefreshStore(familyTTL time.Duration, now func() time.Time) *RefreshStore {
    if now == nil { now = time.Now }
    return &RefreshStore{used: map[string]time.Time{}, families: map[string]time.Time{}, familyTTL: familyTTL, now: now}
}

func (s *RefreshStore) cleanup(now time.Time) {
    for k, exp := range s.used { if !exp.After(now) { delete(s.used, k) } }
    for k, exp := range s.families { if !exp.After(now) { delete(s.families, k) } }
}

// Consume atomically accepts a refresh token once. Reuse revokes the whole family.
func (s *RefreshStore) Consume(jti, family string, exp time.Time) bool {
    s.mu.Lock()
    defer s.mu.Unlock()
    now := s.now()
    s.cleanup(now)
    if _, revoked := s.families[family]; revoked { return false }
    if _, seen := s.used[jti]; seen {
        s.families[family] = now.Add(s.familyTTL)
        return false
    }
    s.used[jti] = exp
    return true
}
