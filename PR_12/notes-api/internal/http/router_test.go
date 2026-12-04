package httpx

import (
    "encoding/json"
    "net/http"
    "net/http/httptest"
    "strings"
    "testing"

    "github.com/swaggo/swag"
    "example.com/notes-api/internal/core"
    "example.com/notes-api/internal/core/service"
    "example.com/notes-api/internal/http/handlers"
    "example.com/notes-api/internal/repo"
)
func testAPI()http.Handler{return NewRouter(handlers.New(service.New(repo.NewNoteRepoMem())))}
func call(h http.Handler,m,path,body string)*httptest.ResponseRecorder{
    r:=httptest.NewRequest(m,path,strings.NewReader(body));if body!=""{r.Header.Set("Content-Type","application/json")}
    w:=httptest.NewRecorder();h.ServeHTTP(w,r);return w
}
func TestGeneratedSwaggerAndUI(t *testing.T){
    raw,err:=swag.ReadDoc();if err!=nil{t.Fatal("Generate documentation before tests: scripts/generate-docs.ps1")}
    var spec struct{Swagger string `json:"swagger"`;BasePath string `json:"basePath"`;Paths map[string]map[string]any `json:"paths"`}
    if err:=json.Unmarshal([]byte(raw),&spec);err!=nil{t.Fatal(err)}
    if spec.Swagger!="2.0" || spec.BasePath!="/api/v1"{t.Fatal("wrong spec version/basePath")}
    for path,methods:=range map[string][]string{"/notes":{"get","post"},"/notes/{id}":{"get","patch","delete"}}{
        for _,method:=range methods{if _,ok:=spec.Paths[path][method];!ok{t.Fatalf("missing %s %s",method,path)}}
    }
    h:=testAPI()
    w:=call(h,"GET","/docs","");if w.Code!=307 || w.Header().Get("Location")!="/docs/index.html"{t.Fatal("/docs redirect failed")}
    w=call(h,"GET","/docs/index.html","");if w.Code!=200 || !strings.Contains(w.Body.String(),"swagger-ui"){t.Fatal("Swagger UI missing")}
    w=call(h,"GET","/docs/doc.json","");if w.Code!=200 || !json.Valid(w.Body.Bytes()){t.Fatal("Swagger JSON not served")}
}
func TestCRUD(t *testing.T){
    h:=testAPI();w:=call(h,"GET","/api/v1/notes","");if w.Code!=200 || strings.TrimSpace(w.Body.String())!="[]"{t.Fatal("empty list")}
    w=call(h,"POST","/api/v1/notes",`{"title":"First","content":"Body"}`);if w.Code!=201{t.Fatal(w.Body.String())}
    var n core.Note;if err:=json.Unmarshal(w.Body.Bytes(),&n);err!=nil{t.Fatal(err)}
    path:=w.Header().Get("Location");if path=="" || n.ID<=0{t.Fatal("missing id/Location")}
    if call(h,"GET",path,"").Code!=200{t.Fatal("get")}
    w=call(h,"PATCH",path,`{"content":""}`);if w.Code!=200{t.Fatal("patch")}
    if err:=json.Unmarshal(w.Body.Bytes(),&n);err!=nil{t.Fatal(err)};if n.Content!="" || n.Title!="First" || n.UpdatedAt==nil{t.Fatal("patch semantics")}
    w=call(h,"DELETE",path,"");if w.Code!=204 || w.Body.Len()!=0{t.Fatal("delete")}
    if call(h,"GET",path,"").Code!=404{t.Fatal("get after delete")}
    if call(h,"GET","/api/v1/notes/abc","").Code!=400{t.Fatal("bad id")}
    if call(h,"POST","/api/v1/notes",`{"title":" "}`).Code!=400{t.Fatal("blank title")}
}
