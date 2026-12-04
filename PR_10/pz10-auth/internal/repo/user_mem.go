package repo

import (
    "golang.org/x/crypto/bcrypt"

    "example.com/pz10-auth/internal/core"
)

type record struct {
    user core.User
    hash []byte
}

type UserMem struct {
    byEmail map[string]record
    byID map[int64]record
    dummy []byte
}

// NewUserMem creates public demonstration accounts; never reuse these passwords.
func NewUserMem(cost int) *UserMem {
    mk := func(id int64, email, role string) record {
        h, err := bcrypt.GenerateFromPassword([]byte("secret123"), cost)
        if err != nil { panic(err) }
        return record{user: core.User{ID: id, Email: email, Role: role}, hash: h}
    }
    dummy, err := bcrypt.GenerateFromPassword([]byte("dummy-not-a-user-password"), cost)
    if err != nil { panic(err) }
    admin := mk(1, "admin@example.com", "admin")
    user := mk(2, "user@example.com", "user")
    return &UserMem{
        byEmail: map[string]record{admin.user.Email: admin, user.user.Email: user},
        byID: map[int64]record{1: admin, 2: user},
        dummy: dummy,
    }
}

func (r *UserMem) CheckPassword(email, password string) (core.User, error) {
    rec, ok := r.byEmail[email]
    if !ok {
        _ = bcrypt.CompareHashAndPassword(r.dummy, []byte(password))
        return core.User{}, core.ErrInvalidCredentials
    }
    if bcrypt.CompareHashAndPassword(rec.hash, []byte(password)) != nil { return core.User{}, core.ErrInvalidCredentials }
    return rec.user, nil
}

func (r *UserMem) ByID(id int64) (core.User, bool) { rec, ok := r.byID[id]; return rec.user, ok }
func (r *UserMem) Count() int { return len(r.byID) }
