package cache

import (
    "context"
    "errors"
    "fmt"
    "os"
    "testing"
    "time"
)

func TestRedisIntegration(t *testing.T) {
    addr:=os.Getenv("TEST_REDIS_ADDR")
    if addr=="" {t.Skip("set TEST_REDIS_ADDR to a local test Redis")}
    prefix:=fmt.Sprintf("pz7:test:%d:",time.Now().UnixNano())
    c:=New(addr,os.Getenv("REDIS_PASSWORD"),prefix)
    defer c.Close()
    ctx,cancel:=context.WithTimeout(context.Background(),5*time.Second);defer cancel()
    defer c.rdb.Del(context.Background(),prefix+"value",prefix+"persistent")
    if err:=c.Ping(ctx);err!=nil{t.Fatal(err)}
    if err:=c.Set(ctx,"value","hello",500*time.Millisecond);err!=nil{t.Fatal(err)}
    v,err:=c.Get(ctx,"value");if err!=nil || v!="hello"{t.Fatalf("value=%s err=%v",v,err)}
    deadline:=time.Now().Add(2*time.Second)
    for {
        _,err=c.Get(ctx,"value")
        if errors.Is(err,ErrMiss){break}
        if err!=nil{t.Fatal(err)}
        if time.Now().After(deadline){t.Fatal("key did not expire")}
        time.Sleep(20*time.Millisecond)
    }
    n,err:=c.TTL(ctx,"value");if err!=nil || n!=-2{t.Fatalf("TTL=%d err=%v",n,err)}
    if err:=c.rdb.Set(ctx,prefix+"persistent","x",0).Err();err!=nil{t.Fatal(err)}
    n,err=c.TTL(ctx,"persistent");if err!=nil || n!=-1{t.Fatalf("TTL=%d err=%v",n,err)}
}
