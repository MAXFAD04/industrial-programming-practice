package repo

import (
    "context"
    "errors"
    "fmt"
    "os"
    "testing"
    "time"
    "golang.org/x/crypto/bcrypt"
    "example.com/pz9-auth/internal/core"
)
func TestPostgresIntegration(t *testing.T){
    dsn:=os.Getenv("TEST_DB_DSN");if dsn==""{t.Skip("set TEST_DB_DSN to a separate prepared pz9_test database")}
    ctx,cancel:=context.WithTimeout(context.Background(),15*time.Second);defer cancel()
    d,pool,err:=Open(ctx,dsn);if err!=nil{t.Fatal(err)};t.Cleanup(func(){_ = pool.Close()})
    users:=NewUserRepo(d);if err:=users.AutoMigrate(ctx);err!=nil{t.Fatal(err)}
    email:=fmt.Sprintf("pz9-test-%d@example.com",time.Now().UnixNano())
    t.Cleanup(func(){c,stop:=context.WithTimeout(context.Background(),3*time.Second);defer stop();if err:=d.WithContext(c).Where("email = ?",email).Delete(&core.User{}).Error;err!=nil{t.Log("test record cleanup failed")}})
    hash,err:=bcrypt.GenerateFromPassword([]byte("test-only-password"),bcrypt.MinCost);if err!=nil{t.Fatal(err)}
    u:=core.User{Email:email,PasswordHash:string(hash)}
    if err:=users.Create(ctx,&u);err!=nil{t.Fatal(err)}
    got,err:=users.ByEmail(ctx,email);if err!=nil || got.ID!=u.ID{t.Fatal("read failed")}
    if bcrypt.CompareHashAndPassword([]byte(got.PasswordHash),[]byte("test-only-password"))!=nil{t.Fatal("stored hash verification failed")}
    dup:=core.User{Email:email,PasswordHash:string(hash)}
    if err:=users.Create(ctx,&dup);!errors.Is(err,ErrEmailTaken){t.Fatalf("want ErrEmailTaken got %v",err)}
    if _,err:=users.ByEmail(ctx,"missing-"+email);!errors.Is(err,ErrUserNotFound){t.Fatal("not-found mapping failed")}
}
