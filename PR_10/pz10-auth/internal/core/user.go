package core

import "errors"

type User struct {
    ID int64
    Email string
    Role string
}

var (
    ErrInvalidCredentials = errors.New("invalid credentials")
    ErrInvalidToken = errors.New("invalid token")
)

type Users interface {
    CheckPassword(email, password string) (User, error)
    ByID(id int64) (User, bool)
    Count() int
}
