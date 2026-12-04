package router

import (
    "bytes"
    "encoding/base64"
    "encoding/json"
    "net/http"
    "net/http/httptest"
    "strings"
    "testing"
    "time"

    gojwt "github.com/golang-jwt/jwt/v5"
    "golang.org/x/crypto/bcrypt"

    "example.com/pz10-auth/internal/core"
    "example.com/pz10-auth/internal/http/middleware"
    "example.com/pz10-auth/internal/platform/jwt"
    "example.com/pz10-auth/internal/repo"
)

var testSecret = []byte("test-secret-test-secret-test-secret-123")

type testEnv struct {
    h http.Handler
    clock time.Time
    mgr *jwt.Manager
}

func newEnv(limit int) *testEnv {
    e := &testEnv{clock: time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)}
    now := func() time.Time { return e.clock }
    e.mgr = jwt.NewManager(testSecret, 15*time.Minute, 168*time.Hour).WithClock(now)
    e.h = New(Deps{
        Users: repo.NewUserMem(bcrypt.MinCost), JWT: e.mgr,
        Store: core.NewRefreshStore(168*time.Hour, now),
        Limiter: middleware.NewLimiter(limit, 5*time.Minute, now),
    })
    return e
}

func (e *testEnv) do(t *testing.T, method, path, token string, body any) *httptest.ResponseRecorder {
    t.Helper()
    var data []byte
    if body != nil {
        var err error
        data, err = json.Marshal(body)
        if err != nil { t.Fatal(err) }
    }
    r := httptest.NewRequest(method, path, bytes.NewReader(data))
    if body != nil { r.Header.Set("Content-Type", "application/json") }
    if token != "" { r.Header.Set("Authorization", "Bearer "+token) }
    r.RemoteAddr = "192.0.2.10:1234"
    w := httptest.NewRecorder()
    e.h.ServeHTTP(w, r)
    return w
}

func want(t *testing.T, w *httptest.ResponseRecorder, code int) {
    t.Helper()
    if w.Code != code { t.Fatalf("status=%d want=%d body=%s", w.Code, code, w.Body.String()) }
}

func (e *testEnv) login(t *testing.T, email string) core.TokenPair {
    t.Helper()
    w := e.do(t, "POST", "/api/v1/login", "", map[string]string{"email": email, "password": "secret123"})
    want(t, w, 200)
    var pair core.TokenPair
    if err := json.Unmarshal(w.Body.Bytes(), &pair); err != nil { t.Fatal(err) }
    if pair.AccessToken == "" || pair.RefreshToken == "" || pair.TokenType != "Bearer" { t.Fatalf("bad pair %+v", pair) }
    return pair
}

func (e *testEnv) signed(t *testing.T, method gojwt.SigningMethod, iss, aud, use string, ttl time.Duration) string {
    t.Helper()
    claims := jwt.Claims{Email: "admin@example.com", Role: "admin", Use: use, RegisteredClaims: gojwt.RegisteredClaims{
        Issuer: iss, Subject: "1", Audience: gojwt.ClaimStrings{aud},
        IssuedAt: gojwt.NewNumericDate(e.clock), ExpiresAt: gojwt.NewNumericDate(e.clock.Add(ttl)), ID: "test-id",
    }}
    s, err := gojwt.NewWithClaims(method, claims).SignedString(testSecret)
    if err != nil { t.Fatal(err) }
    return s
}

func TestLoginAndProtectedRoutes(t *testing.T) {
    e := newEnv(1000)
    admin := e.login(t, "admin@example.com")
    user := e.login(t, "user@example.com")
    want(t, e.do(t, "GET", "/api/v1/me", admin.AccessToken, nil), 200)
    want(t, e.do(t, "GET", "/api/v1/admin/stats", admin.AccessToken, nil), 200)
    want(t, e.do(t, "GET", "/api/v1/me", user.AccessToken, nil), 200)
    want(t, e.do(t, "GET", "/api/v1/admin/stats", user.AccessToken, nil), 403)
    want(t, e.do(t, "GET", "/api/v1/me", "", nil), 401)
    want(t, e.do(t, "GET", "/api/v1/admin/stats", "", nil), 401)
}

func TestInvalidCredentialsAreGeneric(t *testing.T) {
    e := newEnv(1000)
    wrong := e.do(t, "POST", "/api/v1/login", "", map[string]string{"email": "admin@example.com", "password": "wrong"})
    unknown := e.do(t, "POST", "/api/v1/login", "", map[string]string{"email": "none@example.com", "password": "wrong"})
    want(t, wrong, 401)
    want(t, unknown, 401)
    if wrong.Body.String() != unknown.Body.String() { t.Fatal("credential errors differ") }
    want(t, e.do(t, "POST", "/api/v1/login", "", map[string]string{"email": "", "password": ""}), 400)
}

func TestTokenValidation(t *testing.T) {
    e := newEnv(1000)
    good := e.signed(t, gojwt.SigningMethodHS256, jwt.Issuer, jwt.Audience, jwt.UseAccess, time.Hour)
    want(t, e.do(t, "GET", "/api/v1/me", good, nil), 200)
    cases := map[string]string{
        "hs384": e.signed(t, gojwt.SigningMethodHS384, jwt.Issuer, jwt.Audience, jwt.UseAccess, time.Hour),
        "audience": e.signed(t, gojwt.SigningMethodHS256, jwt.Issuer, "other", jwt.UseAccess, time.Hour),
        "issuer": e.signed(t, gojwt.SigningMethodHS256, "other", jwt.Audience, jwt.UseAccess, time.Hour),
        "refresh-as-access": e.signed(t, gojwt.SigningMethodHS256, jwt.Issuer, jwt.Audience, jwt.UseRefresh, time.Hour),
        "expired": e.signed(t, gojwt.SigningMethodHS256, jwt.Issuer, jwt.Audience, jwt.UseAccess, -time.Hour),
        "garbage": "not-a-jwt",
    }
    enc := base64.RawURLEncoding
    cases["alg-none"] = enc.EncodeToString([]byte(`{"alg":"none","typ":"JWT"}`)) + "." + enc.EncodeToString([]byte(`{"sub":"1","role":"admin"}`)) + "."
    for name, token := range cases {
        if w := e.do(t, "GET", "/api/v1/me", token, nil); w.Code != 401 { t.Fatalf("%s: status=%d", name, w.Code) }
    }
}

func TestTamperedPayloadIsRejected(t *testing.T) {
    e := newEnv(1000)
    user := e.login(t, "user@example.com")
    parts := strings.Split(user.AccessToken, ".")
    raw, err := base64.RawURLEncoding.DecodeString(parts[1])
    if err != nil { t.Fatal(err) }
    var payload map[string]any
    if err := json.Unmarshal(raw, &payload); err != nil { t.Fatal(err) }
    payload["role"] = "admin"
    changed, err := json.Marshal(payload)
    if err != nil { t.Fatal(err) }
    forged := parts[0] + "." + base64.RawURLEncoding.EncodeToString(changed) + "." + parts[2]
    want(t, e.do(t, "GET", "/api/v1/admin/stats", forged, nil), 401)
}

func TestAccessExpiryAndRefreshRotation(t *testing.T) {
    e := newEnv(1000)
    first := e.login(t, "admin@example.com")
    e.clock = e.clock.Add(16 * time.Minute)
    want(t, e.do(t, "GET", "/api/v1/me", first.AccessToken, nil), 401)
    w := e.do(t, "POST", "/api/v1/refresh", "", map[string]string{"refresh_token": first.RefreshToken})
    want(t, w, 200)
    var second core.TokenPair
    if err := json.Unmarshal(w.Body.Bytes(), &second); err != nil { t.Fatal(err) }
    if second.AccessToken == first.AccessToken || second.RefreshToken == first.RefreshToken { t.Fatal("tokens were not rotated") }
    want(t, e.do(t, "GET", "/api/v1/me", second.AccessToken, nil), 200)
    want(t, e.do(t, "POST", "/api/v1/refresh", "", map[string]string{"refresh_token": first.RefreshToken}), 401)
    want(t, e.do(t, "POST", "/api/v1/refresh", "", map[string]string{"refresh_token": second.RefreshToken}), 401)
}

func TestAccessTokenCannotRefreshAndRefreshCannotAccess(t *testing.T) {
    e := newEnv(1000)
    pair := e.login(t, "user@example.com")
    want(t, e.do(t, "POST", "/api/v1/refresh", "", map[string]string{"refresh_token": pair.AccessToken}), 401)
    want(t, e.do(t, "GET", "/api/v1/me", pair.RefreshToken, nil), 401)
}

func TestABAC(t *testing.T) {
    e := newEnv(1000)
    admin := e.login(t, "admin@example.com")
    user := e.login(t, "user@example.com")
    want(t, e.do(t, "GET", "/api/v1/users/2", user.AccessToken, nil), 200)
    want(t, e.do(t, "GET", "/api/v1/users/1", user.AccessToken, nil), 403)
    want(t, e.do(t, "GET", "/api/v1/users/999", user.AccessToken, nil), 403)
    want(t, e.do(t, "GET", "/api/v1/users/2", admin.AccessToken, nil), 200)
    want(t, e.do(t, "GET", "/api/v1/users/999", admin.AccessToken, nil), 404)
    want(t, e.do(t, "GET", "/api/v1/users/abc", admin.AccessToken, nil), 400)
}

func TestLoginRateLimit(t *testing.T) {
    e := newEnv(5)
    for i := 0; i < 5; i++ {
        want(t, e.do(t, "POST", "/api/v1/login", "", map[string]string{"email": "admin@example.com", "password": "wrong"}), 401)
    }
    w := e.do(t, "POST", "/api/v1/login", "", map[string]string{"email": "admin@example.com", "password": "secret123"})
    want(t, w, 429)
    if w.Header().Get("Retry-After") == "" { t.Fatal("Retry-After missing") }
    e.clock = e.clock.Add(6 * time.Minute)
    want(t, e.do(t, "POST", "/api/v1/login", "", map[string]string{"email": "admin@example.com", "password": "secret123"}), 200)
}
