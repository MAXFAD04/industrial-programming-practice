package middleware

import (
    "context"
    "net/http"
    "strings"

    "example.com/pz10-auth/internal/http/respond"
    "example.com/pz10-auth/internal/platform/jwt"
)

type ctxKey struct{}

func FromContext(ctx context.Context) (*jwt.Claims, bool) {
    c, ok := ctx.Value(ctxKey{}).(*jwt.Claims)
    return c, ok && c != nil
}

func bearer(header string) (string, bool) {
    scheme, token, ok := strings.Cut(header, " ")
    if !ok || !strings.EqualFold(scheme, "Bearer") || token == "" || strings.ContainsAny(token, " \t") { return "", false }
    return token, true
}

// AuthN accepts only valid access tokens, never refresh tokens.
func AuthN(m *jwt.Manager) func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            raw, ok := bearer(r.Header.Get("Authorization"))
            if !ok { respond.Unauthorized(w, "unauthorized"); return }
            claims, err := m.Parse(raw, jwt.UseAccess)
            if err != nil { respond.Unauthorized(w, "unauthorized"); return }
            next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), ctxKey{}, claims)))
        })
    }
}
