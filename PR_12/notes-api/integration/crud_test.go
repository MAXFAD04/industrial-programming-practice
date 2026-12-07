//go:build integration

package integration

import (
    "encoding/json"
    "net/http/httptest"
    "example.com/notes-api/internal/core/service"
    httpx "example.com/notes-api/internal/http"
    "example.com/notes-api/internal/http/handlers"
    "example.com/notes-api/internal/repo"
    "strconv"
    "testing"
    "time"

    "example.com/notes-api/internal/core"
)

func TestCRUD_HTTPAndDatabase(t *testing.T){
    t.Parallel();e:=newEnvironment(t)
    if got:=count(t,e);got!=0{t.Fatalf("initial count=%d",got)}
    r:=e.request(t,"GET","/api/v1/notes",nil);status(t,r,200)
    var empty []core.Note;if err:=json.Unmarshal(r.Body,&empty);err!=nil{t.Fatal(err)}
    if empty==nil || len(empty)!=0{t.Fatal("fresh list must be []")}
    fixture,err:=fixtures.ReadFile("testdata/create.json");if err!=nil{t.Fatal(err)}
    r=e.raw(t,"POST","/api/v1/notes",fixture,"application/json");status(t,r,201)
    created:=note(t,r)
    var fields map[string]json.RawMessage
    if err:=json.Unmarshal(r.Body,&fields);err!=nil{t.Fatal(err)}
    for _,key:=range []string{"id","title","content","createdAt"}{if _,ok:=fields[key];!ok{t.Fatalf("missing JSON field %s",key)}}
    if _,exists:=fields["updatedAt"];exists{t.Fatal("new note must omit updatedAt")}
    if len(fields)!=4{t.Fatalf("unexpected JSON fields: %s",r.Body)}
    if created.ID<=0 || created.Title!="Integration note" || created.Content!="From fixture" || created.CreatedAt.IsZero() || created.UpdatedAt!=nil{t.Fatalf("bad created note: %+v",created)}
    path:="/api/v1/notes/"+strconv.FormatInt(created.ID,10)
    if r.Header.Get("Location")!=path{t.Fatalf("Location=%q want=%q",r.Header.Get("Location"),path)}
    var stored core.Note
    if err:=e.Pool.QueryRow(testContext(t),"SELECT id,title,content,created_at,updated_at FROM notes WHERE id=$1",created.ID).Scan(&stored.ID,&stored.Title,&stored.Content,&stored.CreatedAt,&stored.UpdatedAt);err!=nil{t.Fatal(err)}
    if stored.Title!=created.Title || stored.Content!=created.Content || !stored.CreatedAt.Equal(created.CreatedAt) || stored.UpdatedAt!=nil{t.Fatalf("DB differs: %+v",stored)}
    r=e.request(t,"GET",path,nil);status(t,r,200)
    got:=note(t,r);if got.ID!=created.ID || got.Title!=created.Title || got.Content!=created.Content{t.Fatal("GET differs from POST")}
    r=e.request(t,"PATCH",path,map[string]string{"content":"Updated through API"});status(t,r,200)
    updated:=note(t,r)
    if updated.Title!=created.Title || updated.Content!="Updated through API" || !updated.CreatedAt.Equal(created.CreatedAt) || updated.UpdatedAt==nil{t.Fatalf("bad PATCH: %+v",updated)}
    if err:=e.Pool.QueryRow(testContext(t),"SELECT content,updated_at FROM notes WHERE id=$1",created.ID).Scan(&stored.Content,&stored.UpdatedAt);err!=nil{t.Fatal(err)}
    if stored.Content!=updated.Content || stored.UpdatedAt==nil || !stored.UpdatedAt.Equal(*updated.UpdatedAt){t.Fatal("PATCH not persisted")}
    r=e.request(t,"PATCH",path,map[string]string{"content":""});status(t,r,200)
    if note(t,r).Content!=""{t.Fatal("empty string must clear content")}
    var content string;if err:=e.Pool.QueryRow(testContext(t),"SELECT content FROM notes WHERE id=$1",created.ID).Scan(&content);err!=nil || content!=""{t.Fatal("clear-content not persisted",err)}
    r=e.request(t,"DELETE",path,nil);status(t,r,204)
    if got:=count(t,e);got!=0{t.Fatalf("rows after DELETE=%d",got)}
    status(t,e.request(t,"GET",path,nil),404)
    status(t,e.request(t,"DELETE",path,nil),404)
}

func TestList_PersistsAcrossHTTPServers(t *testing.T){
    t.Parallel();e:=newEnvironment(t)
    a:=create(t,e,"First","A");b:=create(t,e,"Second","B")
    r:=e.request(t,"GET","/api/v1/notes",nil);status(t,r,200)
    var list []core.Note;if err:=json.Unmarshal(r.Body,&list);err!=nil{t.Fatal(err)}
    if len(list)!=2 || list[0].ID!=a.ID || list[1].ID!=b.ID{t.Fatal("list ordering/id mismatch")}
    if got:=count(t,e);got!=2{t.Fatal("create not persisted")}
    // New router, handlers, service and repository use the same real database.
    other:=httptest.NewServer(httpx.NewRouter(handlers.New(service.New(repo.NewNoteRepoPG(e.Pool)))))
    t.Cleanup(other.Close)
    otherClient:=other.Client();otherClient.Timeout=10*time.Second;t.Cleanup(otherClient.CloseIdleConnections)
    second:=&environment{URL:other.URL,Client:otherClient,Pool:e.Pool}
    status(t,second.request(t,"GET","/api/v1/notes/"+strconv.FormatInt(a.ID,10),nil),200)
}

// PostgreSQL timestamptz uses microseconds; compare at the persistence boundary.
func TestTimestamp_RoundTripPrecision(t *testing.T){
    t.Parallel();e:=newEnvironment(t)
    n:=create(t,e,"Time","Value")
    var at time.Time
    if err:=e.Pool.QueryRow(testContext(t),"SELECT created_at FROM notes WHERE id=$1",n.ID).Scan(&at);err!=nil{t.Fatal(err)}
    if !at.Equal(n.CreatedAt){t.Fatalf("response time %s != DB %s",n.CreatedAt,at)}
}
