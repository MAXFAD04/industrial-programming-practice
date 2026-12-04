package httpapi

import (
    "context"
    "errors"
    "net/http/httptest"
    "strings"
    "testing"
    "time"
    "example.com/pz7-redis/internal/cache"
)

type fakeStore struct { values map[string]string; fail bool }
func (f *fakeStore) Set(_ context.Context, k,v string,_ time.Duration) error {
    if f.fail { return errors.New("offline") }; f.values[k]=v; return nil
}
func (f *fakeStore) Get(_ context.Context,k string)(string,error) {
    if f.fail { return "", errors.New("offline") }
    v,ok:=f.values[k]; if !ok { return "",cache.ErrMiss }; return v,nil
}
func (f *fakeStore) TTL(_ context.Context,k string)(int64,error) {
    if f.fail { return 0,errors.New("offline") }; if _,ok:=f.values[k];!ok{return -2,nil};return 10,nil
}
func TestEndpoints(t *testing.T) {
    store:=&fakeStore{values:make(map[string]string)}
    h:=NewHandler(store,10*time.Second)
    for _,tc:=range []struct{path string;code int;text string}{
        {"/set",400,"key required"},
        {"/get",400,"key required"},
        {"/ttl",400,"key required"},
        {"/get?key=missing",404,"key not found"},
        {"/set?key=test&value=hello",200,"OK: test=hello"},
        {"/get?key=test",200,"VALUE: test=hello"},
        {"/ttl?key=test",200,"10s"},
        {"/ttl?key=missing",200,"-2"},
    } {
        w:=httptest.NewRecorder();h.ServeHTTP(w,httptest.NewRequest("GET",tc.path,nil))
        if w.Code!=tc.code || !strings.Contains(w.Body.String(),tc.text){t.Fatalf("%s: %d %s",tc.path,w.Code,w.Body.String())}
    }
    store.fail=true
    w:=httptest.NewRecorder();h.ServeHTTP(w,httptest.NewRequest("GET","/get?key=test",nil))
    if w.Code!=503{t.Fatal("connection error must not become 404")}
}
func TestCacheAside(t *testing.T) {
    store:=&fakeStore{values:make(map[string]string)}
    h:=NewHandler(store,10*time.Second)
    for _,source:=range []string{"backend","cache"}{
        w:=httptest.NewRecorder();h.ServeHTTP(w,httptest.NewRequest("GET","/data",nil))
        if w.Code!=200 || !strings.Contains(w.Body.String(),`"source":"`+source+`"`){t.Fatal(w.Body.String())}
    }
}
