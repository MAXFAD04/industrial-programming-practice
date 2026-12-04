package service

import (
    "errors"
    "fmt"
    "testing"

    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/require"
)

// Stub returns known values; no network, DB, clock, files or env variables.
type stubRepo struct{users map[string]User}
func(r stubRepo)ByEmail(email string)(User,error){
    u,ok:=r.users[email]
    if !ok{return User{},ErrNotFound}
    return u,nil
}

type repoFunc func(string)(User,error)
func(fn repoFunc)ByEmail(email string)(User,error){return fn(email)}

var _ UserRepo=stubRepo{}
var _ UserRepo=repoFunc(nil)

func TestService_FindIDByEmail(t *testing.T){
    t.Run("found",func(t *testing.T){
        svc:=New(stubRepo{users:map[string]User{"test@example.com":{ID:42,Email:"test@example.com"}}})
        id,err:=svc.FindIDByEmail("test@example.com")
        require.NoError(t,err)
        assert.Equal(t,int64(42),id)
    })
    t.Run("not_found",func(t *testing.T){
        svc:=New(stubRepo{users:map[string]User{}})
        id,err:=svc.FindIDByEmail("missing@example.com")
        require.Error(t,err)
        assert.ErrorIs(t,err,ErrNotFound)
        assert.Zero(t,id)
    })
    t.Run("repository_failure",func(t *testing.T){
        cause:=errors.New("repository unavailable")
        calls:=0
        svc:=New(repoFunc(func(email string)(User,error){
            calls++
            assert.Equal(t,"exact@example.com",email)
            return User{},fmt.Errorf("lookup: %w",cause)
        }))
        id,err:=svc.FindIDByEmail("exact@example.com")
        require.Error(t,err)
        assert.ErrorIs(t,err,cause)
        assert.Zero(t,id)
        assert.Equal(t,1,calls)
    })
    t.Run("empty_email_is_forwarded",func(t *testing.T){
        calls:=0
        svc:=New(repoFunc(func(email string)(User,error){
            calls++
            assert.Empty(t,email)
            return User{},ErrNotFound
        }))
        id,err:=svc.FindIDByEmail("")
        require.ErrorIs(t,err,ErrNotFound)
        assert.Zero(t,id)
        assert.Equal(t,1,calls)
    })
}
