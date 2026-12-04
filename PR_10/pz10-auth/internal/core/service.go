package core

import (
    "strings"

    "example.com/pz10-auth/internal/platform/jwt"
)

type TokenPair struct {
    AccessToken string `json:"access_token"`
    RefreshToken string `json:"refresh_token"`
    Token string `json:"token"`
    TokenType string `json:"token_type"`
    ExpiresIn int `json:"expires_in"`
}

type Service struct {
    users Users
    tokens *jwt.Manager
    store *RefreshStore
}

func NewService(users Users, tokens *jwt.Manager, store *RefreshStore) *Service {
    return &Service{users: users, tokens: tokens, store: store}
}

func (s *Service) Users() Users { return s.users }

func (s *Service) Login(email, password string) (TokenPair, error) {
    u, err := s.users.CheckPassword(strings.ToLower(strings.TrimSpace(email)), password)
    if err != nil { return TokenPair{}, err }
    family, err := jwt.NewID()
    if err != nil { return TokenPair{}, err }
    return s.pair(u, family)
}

func (s *Service) Refresh(raw string) (TokenPair, error) {
    claims, err := s.tokens.Parse(raw, jwt.UseRefresh)
    if err != nil { return TokenPair{}, ErrInvalidToken }
    id, err := claims.UserID()
    if err != nil { return TokenPair{}, ErrInvalidToken }
    if !s.store.Consume(claims.ID, claims.Family, claims.ExpiresAt.Time) { return TokenPair{}, ErrInvalidToken }
    u, ok := s.users.ByID(id)
    if !ok { return TokenPair{}, ErrInvalidToken }
    return s.pair(u, claims.Family)
}

func (s *Service) pair(u User, family string) (TokenPair, error) {
    access, err := s.tokens.Issue(jwt.UseAccess, u.ID, u.Email, u.Role, "")
    if err != nil { return TokenPair{}, err }
    refresh, err := s.tokens.Issue(jwt.UseRefresh, u.ID, u.Email, u.Role, family)
    if err != nil { return TokenPair{}, err }
    return TokenPair{AccessToken: access, RefreshToken: refresh, Token: access, TokenType: "Bearer", ExpiresIn: int(s.tokens.AccessTTL().Seconds())}, nil
}
