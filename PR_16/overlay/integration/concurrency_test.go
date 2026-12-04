//go:build integration

package integration

import (
    "bytes"
    "encoding/json"
    "fmt"
    "io"
    "net/http"
    "sync"
    "testing"
)

func TestConcurrentCreates_NoLostWrites(t *testing.T){
    t.Parallel();e:=newEnvironment(t)
    const requests=12
    type result struct{ID int64;Err error}
    results:=make(chan result,requests)
    var wg sync.WaitGroup
    ctx:=testContext(t)
    for i:=0;i<requests;i++{wg.Add(1);go func(i int){
        defer wg.Done()
        body:=[]byte(fmt.Sprintf(`{"title":"Concurrent-%d","content":"Value"}`,i))
        req,err:=http.NewRequestWithContext(ctx,"POST",e.URL+"/api/v1/notes",bytes.NewReader(body));if err!=nil{results<-result{Err:err};return}
        req.Header.Set("Content-Type","application/json")
        resp,err:=e.Client.Do(req);if err!=nil{results<-result{Err:err};return}
        defer resp.Body.Close()
        data,err:=io.ReadAll(io.LimitReader(resp.Body,1<<20));if err!=nil{results<-result{Err:err};return}
        if resp.StatusCode!=201{results<-result{Err:fmt.Errorf("HTTP %d: %s",resp.StatusCode,data)};return}
        var n struct{ID int64 `json:"id"`};if err:=json.Unmarshal(data,&n);err!=nil{results<-result{Err:err};return}
        results<-result{ID:n.ID}
    }(i)}
    wg.Wait();close(results)
    seen:=map[int64]bool{}
    for r:=range results{
        if r.Err!=nil{t.Error(r.Err);continue}
        if r.ID<=0 || seen[r.ID]{t.Errorf("invalid/duplicate id=%d",r.ID)}
        seen[r.ID]=true
    }
    if len(seen)!=requests{t.Errorf("unique ids=%d want %d",len(seen),requests)}
    if got:=count(t,e);got!=requests{t.Errorf("persisted rows=%d want %d",got,requests)}
}
