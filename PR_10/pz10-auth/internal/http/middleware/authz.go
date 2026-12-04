package middleware

import (
    "net/http"

    "example.com/pz10-auth/internal/http/respond"
)

func AuthZRoles(allowed ...string) func(http.Handler) http.Handler {
    set := make(map[string]struct{}, len(allowed))
    for _, role := range allowed { set[role] = struct{}{} }
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            claims, ok := FromContext(r.Context())
            if !ok { respond.Unauthorized(w, "unauthorized"); return }
            if _, allowedRole := set[claims.Role]; !allowedRole { respond.Error(w, http.StatusForbidden, "forbidden"); return }
            next.ServeHTTP(w, r)
        })
    }
}
