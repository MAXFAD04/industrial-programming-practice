package notes

import (
    "net/http/httptest"
    "strings"
    "testing"
)
func TestInvalidInput(t *testing.T){
    h:=NewHandler(nil).Routes()
    for _,tc:=range []struct{method,path,body string}{
        {"POST","/",`{}`},
        {"POST","/",`null`},
        {"POST","/",`{"title":"   "}`},
        {"PATCH","/abc",`{}`},
        {"PATCH","/abc",`{"title":""}`},
        {"GET","/?limit=abc",""},
        {"GET","/?skip=-1",""},
        {"GET","/?after=bad",""},
    }{
        r:=httptest.NewRequest(tc.method,tc.path,strings.NewReader(tc.body))
        if tc.body!=""{r.Header.Set("Content-Type","application/json")}
        w:=httptest.NewRecorder();h.ServeHTTP(w,r)
        if w.Code!=400{t.Fatalf("%s %s: %d %s",tc.method,tc.path,w.Code,w.Body.String())}
    }
}
