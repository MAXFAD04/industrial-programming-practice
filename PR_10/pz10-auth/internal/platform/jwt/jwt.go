package jwt

import (
    "crypto/rand"
    "encoding/hex"
    "errors"
    "strconv"
    "time"

    gojwt "github.com/golang-jwt/jwt/v5"
)

const (
    Issuer = "pz10-auth"
    Audience = "pz10-clients"
    UseAccess = "access"
    UseRefresh = "refresh"
)

var ErrInvalid = errors.New("invalid token")

type Claims struct {
    Email string `json:"email"`
    Role string `json:"role"`
    Use string `json:"use"`
    Family string `json:"fid,omitempty"`
    gojwt.RegisteredClaims
}

func (c *Claims) UserID() (int64, error) { return strconv.ParseInt(c.Subject, 10, 64) }

type Manager struct {
    secret []byte
    accessTTL time.Duration
    refreshTTL time.Duration
    now func() time.Time
}

func NewManager(secret []byte, accessTTL, refreshTTL time.Duration) *Manager {
    return &Manager{secret: append([]byte(nil), secret...), accessTTL: accessTTL, refreshTTL: refreshTTL, now: time.Now}
}

func (m *Manager) WithClock(now func() time.Time) *Manager { m.now = now; return m }
func (m *Manager) AccessTTL() time.Duration { return m.accessTTL }

func NewID() (string, error) {
    b := make([]byte, 16)
    if _, err := rand.Read(b); err != nil { return "", err }
    return hex.EncodeToString(b), nil
}

// Issue signs an access or refresh token. Refresh tokens carry a family id.
func (m *Manager) Issue(use string, id int64, email, role, family string) (string, error) {
    ttl := m.accessTTL
    if use == UseRefresh { ttl = m.refreshTTL } else if use != UseAccess { return "", errors.New("unknown token use") }
    jti, err := NewID()
    if err != nil { return "", err }
    now := m.now()
    claims := Claims{
        Email: email, Role: role, Use: use, Family: family,
        RegisteredClaims: gojwt.RegisteredClaims{
            Issuer: Issuer, Subject: strconv.FormatInt(id, 10), Audience: gojwt.ClaimStrings{Audience},
            IssuedAt: gojwt.NewNumericDate(now), NotBefore: gojwt.NewNumericDate(now),
            ExpiresAt: gojwt.NewNumericDate(now.Add(ttl)), ID: jti,
        },
    }
    return gojwt.NewWithClaims(gojwt.SigningMethodHS256, claims).SignedString(m.secret)
}

// Parse verifies signature, algorithm, issuer, audience, time claims and token purpose.
func (m *Manager) Parse(raw, use string) (*Claims, error) {
    claims := &Claims{}
    tok, err := gojwt.ParseWithClaims(raw, claims,
        func(*gojwt.Token) (any, error) { return m.secret, nil },
        gojwt.WithValidMethods([]string{"HS256"}),
        gojwt.WithIssuer(Issuer), gojwt.WithAudience(Audience),
        gojwt.WithExpirationRequired(), gojwt.WithIssuedAt(),
        gojwt.WithTimeFunc(m.now), gojwt.WithLeeway(5*time.Second),
    )
    if err != nil || tok == nil || !tok.Valid { return nil, ErrInvalid }
    if claims.Use != use || claims.Subject == "" || claims.ID == "" || claims.ExpiresAt == nil { return nil, ErrInvalid }
    if _, err := claims.UserID(); err != nil { return nil, ErrInvalid }
    if use == UseRefresh && claims.Family == "" { return nil, ErrInvalid }
    return claims, nil
}
