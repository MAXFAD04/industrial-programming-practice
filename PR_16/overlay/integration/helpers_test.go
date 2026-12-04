//go:build integration

package integration

import (
    "bytes"
    "context"
    "crypto/rand"
    "embed"
    "encoding/hex"
    "encoding/json"
    "io"
    "mime"
    "net/http"
    "net/http/httptest"
    "os"
    "testing"
    "time"

    "github.com/jackc/pgx/v5"
    "github.com/jackc/pgx/v5/pgxpool"
    "example.com/notes-api/internal/core"
    "example.com/notes-api/internal/core/service"
    httpx "example.com/notes-api/internal/http"
    "example.com/notes-api/internal/http/handlers"
    "example.com/notes-api/internal/platform/postgres"
    "example.com/notes-api/internal/repo"
)

//go:embed testdata/*.json
var fixtures embed.FS

type environment struct{
    URL string
    Client *http.Client
    Pool *pgxpool.Pool
    Store *repo.NoteRepoPG
    Schema string
}

func testContext(t *testing.T)context.Context{
    t.Helper();ctx,cancel:=context.WithTimeout(context.Background(),10*time.Second);t.Cleanup(cancel);return ctx
}

func newEnvironment(t *testing.T)*environment{
    t.Helper()
    dsn:=os.Getenv("PZ16_TEST_DATABASE_URL")
    if dsn==""{t.Fatal("PZ16_TEST_DATABASE_URL is required for explicit -tags=integration runs; start the dedicated test DB")}
    cfg,err:=pgxpool.ParseConfig(dsn);if err!=nil{t.Fatal("invalid test DSN")}
    if cfg.ConnConfig.Database!="notes_test_pz16"{t.Fatal("refusing DB other than notes_test_pz16; never use production/PZ14 DSN")}
    switch cfg.ConnConfig.Host{case "127.0.0.1","localhost","::1":default:t.Fatal("test DB must be on a loopback host for this lab")}
    cfg.MaxConns=4;cfg.MinConns=0;cfg.ConnConfig.ConnectTimeout=5*time.Second
    ctx:=testContext(t)
    admin,err:=pgxpool.NewWithConfig(ctx,cfg);if err!=nil{t.Fatal(err)}
    t.Cleanup(admin.Close)
    if err:=admin.Ping(ctx);err!=nil{t.Fatal("test PostgreSQL is unavailable; verify compose health")}
    var random [12]byte;if _,err:=rand.Read(random[:]);err!=nil{t.Fatal(err)}
    schema:="pz16_"+hex.EncodeToString(random[:])
    quoted:=pgx.Identifier{schema}.Sanitize()
    if _,err:=admin.Exec(ctx,"CREATE SCHEMA "+quoted);err!=nil{t.Fatal(err)}
    t.Logf("isolated schema: %s",schema)
    t.Cleanup(func(){
        cleanup,cancel:=context.WithTimeout(context.Background(),10*time.Second);defer cancel()
        if _,err:=admin.Exec(cleanup,"DROP SCHEMA "+quoted+" CASCADE");err!=nil{t.Errorf("cleanup %s: %v",schema,err)}
    })
    appCfg,err:=pgxpool.ParseConfig(dsn);if err!=nil{t.Fatal("invalid test DSN")}
    appCfg.MaxConns=4;appCfg.MinConns=0;appCfg.ConnConfig.ConnectTimeout=5*time.Second
    // Every physical connection gets the same test-specific search_path.
    appCfg.AfterConnect=func(ctx context.Context,c *pgx.Conn)error{
        _,err:=c.Exec(ctx,"SET search_path TO "+quoted);return err
    }
    pool,err:=pgxpool.NewWithConfig(ctx,appCfg);if err!=nil{t.Fatal(err)}
    t.Cleanup(pool.Close)
    if err:=pool.Ping(ctx);err!=nil{t.Fatal(err)}
    if err:=postgres.ApplyNotesSchema(ctx,pool);err!=nil{t.Fatal(err)}
    storage:=repo.NewNoteRepoPG(pool)
    handler:=handlers.New(service.New(storage))
    srv:=httptest.NewServer(httpx.NewRouter(handler))
    t.Cleanup(srv.Close)
    client:=srv.Client();client.Timeout=10*time.Second
    // Cleanup order: client, HTTP server, app pool, schema, admin pool.
    t.Cleanup(client.CloseIdleConnections)
    return &environment{URL:srv.URL,Client:client,Pool:pool,Store:storage,Schema:schema}
}

type response struct{Status int;Header http.Header;Body []byte}
func(e *environment)request(t *testing.T,method,path string,body any)response{
    t.Helper();var data []byte
    if body!=nil{var err error;data,err=json.Marshal(body);if err!=nil{t.Fatal(err)}}
    return e.raw(t,method,path,data,"application/json")
}
func(e *environment)raw(t *testing.T,method,path string,data []byte,contentType string)response{
    t.Helper();req,err:=http.NewRequestWithContext(testContext(t),method,e.URL+path,bytes.NewReader(data));if err!=nil{t.Fatal(err)}
    if contentType!=""{req.Header.Set("Content-Type",contentType)}
    resp,err:=e.Client.Do(req);if err!=nil{t.Fatal(err)}
    defer resp.Body.Close()
    b,err:=io.ReadAll(io.LimitReader(resp.Body,2<<20));if err!=nil{t.Fatal(err)}
    return response{Status:resp.StatusCode,Header:resp.Header.Clone(),Body:b}
}
func status(t *testing.T,r response,want int){
    t.Helper();if r.Status!=want{t.Fatalf("HTTP %d want %d; body=%s",r.Status,want,r.Body)}
    if want==204{if len(r.Body)!=0{t.Fatalf("204 has body %q",r.Body)};return}
    mt,_,err:=mime.ParseMediaType(r.Header.Get("Content-Type"));if err!=nil || mt!="application/json"{t.Fatalf("not JSON: %q",r.Header.Get("Content-Type"))}
    if !json.Valid(r.Body){t.Fatalf("invalid JSON %q",r.Body)}
}
func note(t *testing.T,r response)core.Note{
    t.Helper();var n core.Note;if err:=json.Unmarshal(r.Body,&n);err!=nil{t.Fatal(err)};return n
}
func create(t *testing.T,e *environment,title,content string)core.Note{
    t.Helper();r:=e.request(t,"POST","/api/v1/notes",map[string]string{"title":title,"content":content});status(t,r,201);return note(t,r)
}
func count(t *testing.T,e *environment)int{
    t.Helper();var n int;if err:=e.Pool.QueryRow(testContext(t),"SELECT count(*) FROM notes").Scan(&n);err!=nil{t.Fatal(err)};return n
}
