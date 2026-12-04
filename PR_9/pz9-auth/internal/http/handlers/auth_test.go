package handlers

import (
    "context"
    "encoding/json"
    "errors"
    "net/http"
    "net/http/httptest"
    "strings"
    "testing"

    "golang.org/x/crypto/bcrypt"
    "example.com/pz9-auth/internal/core"
    "example.com/pz9-auth/internal/repo"
)
type fakeUsers struct{items map[string]core.User;fail bool}
func(f *fakeUsers)Create(_ context.Context,u *core.User)error{
    if f.fail{return errors.New("offline")};if _,ok:=f.items[u.Email];ok{return repo.ErrEmailTaken};u.ID=int64(len(f.items)+1);f.items[u.Email]=*u;return nil
}
func(f *fakeUsers)ByEmail(_ context.Context,email string)(core.User,error){
    if f.fail{return core.User{},errors.New("offline")};u,ok:=f.items[email];if !ok{return core.User{},repo.ErrUserNotFound};return u,nil
}
func call(t *testing.T,h http.HandlerFunc,email,password string)*httptest.ResponseRecorder{
    t.Helper();data,err:=json.Marshal(credentials{Email:email,Password:password});if err!=nil{t.Fatal(err)}
    r:=httptest.NewRequest("POST","/auth",strings.NewReader(string(data)));r.Header.Set("Content-Type","application/json")
    w:=httptest.NewRecorder();h.ServeHTTP(w,r);return w
}
func TestRegisterLogin(t *testing.T){
    store:=&fakeUsers{items:make(map[string]core.User)}
    // Cost=4 only accelerates tests; runtime config rejects values below 10.
    h,err:=New(store,bcrypt.MinCost);if err!=nil{t.Fatal(err)}
    w:=call(t,h.Register," User@Example.com ","Secret123!");if w.Code!=201{t.Fatal(w.Code,w.Body.String())}
    u:=store.items["user@example.com"]
    if u.PasswordHash=="Secret123!" || bcrypt.CompareHashAndPassword([]byte(u.PasswordHash),[]byte("Secret123!"))!=nil{t.Fatal("stored password is not a valid bcrypt hash")}
    if strings.Contains(w.Body.String(),"password") || strings.Contains(w.Body.String(),u.PasswordHash){t.Fatal("secret leaked in response")}
    if call(t,h.Register,"user@example.com","AnotherPass").Code!=409{t.Fatal("duplicate")}
    if call(t,h.Login,"USER@example.com","Secret123!").Code!=200{t.Fatal("login")}
    wrong:=call(t,h.Login,"user@example.com","wrong")
    unknown:=call(t,h.Login,"unknown@example.com","wrong")
    if wrong.Code!=401 || unknown.Code!=401 || wrong.Body.String()!=unknown.Body.String(){t.Fatal("credential failures must be generic")}
    if call(t,h.Register,"second@example.com","Secret123!").Code!=201{t.Fatal("second registration")}
    if store.items["second@example.com"].PasswordHash==u.PasswordHash{t.Fatal("salts must differ")}
    store.fail=true
    if call(t,h.Login,"user@example.com","Secret123!").Code!=500{t.Fatal("DB failure must not become invalid_credentials")}
}
func TestPasswordBoundaries(t *testing.T){
    store:=&fakeUsers{items:make(map[string]core.User)};h,err:=New(store,bcrypt.MinCost);if err!=nil{t.Fatal(err)}
    for _,tc:=range []struct{email,password string;code int}{
        {"short@example.com","1234567",400},
        {"bad-email","Secret123!",400},
        {"long@example.com",strings.Repeat("a",73),400},
        {"unicode-long@example.com",strings.Repeat("я",37),400},
        {"limit@example.com",strings.Repeat("a",72),201},
        {"unicode@example.com",strings.Repeat("я",8),201},
    }{if w:=call(t,h.Register,tc.email,tc.password);w.Code!=tc.code{t.Fatalf("email=%s code=%d want=%d",tc.email,w.Code,tc.code)}}
}
func BenchmarkHashCost(b *testing.B){
    for _,tc:=range []struct{name string;cost int}{{"10",10},{"12",12},{"14",14}}{
        b.Run(tc.name,func(b *testing.B){for i:=0;i<b.N;i++{if _,err:=bcrypt.GenerateFromPassword([]byte("benchmark-not-a-real-secret"),tc.cost);err!=nil{b.Fatal(err)}}})
    }
}
