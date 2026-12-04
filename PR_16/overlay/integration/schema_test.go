//go:build integration

package integration

import (
    "errors"
    "testing"
    "time"

    "github.com/jackc/pgx/v5/pgconn"
    "example.com/notes-api/internal/core"
    "example.com/notes-api/internal/platform/postgres"
)

func TestSchema_IdempotentAndConstraints(t *testing.T){
    t.Parallel();e:=newEnvironment(t)
    create(t,e,"Keep migration data","Value")
    if err:=postgres.ApplyNotesSchema(testContext(t),e.Pool);err!=nil{t.Fatal(err)}
    if got:=count(t,e);got!=1{t.Fatal("reapplying schema lost data")}
    var indexes int
    if err:=e.Pool.QueryRow(testContext(t),"SELECT count(*) FROM pg_indexes WHERE schemaname=$1 AND tablename='notes'",e.Schema).Scan(&indexes);err!=nil{t.Fatal(err)}
    if indexes<2{t.Fatalf("expected PK and created/id indexes, got %d",indexes)}
    _,err:=e.Pool.Exec(testContext(t),"INSERT INTO notes(title,content) VALUES(NULL,'x')")
    var pgerr *pgconn.PgError
    if !errors.As(err,&pgerr) || pgerr.Code!="23502"{t.Fatalf("expected NOT NULL SQLSTATE, got %v",err)}
    if got:=count(t,e);got!=1{t.Fatal("constraint failure changed row count")}
}

func TestTransaction_CreatePairRollback(t *testing.T){
    t.Parallel();e:=newEnvironment(t)
    // Fault injection scoped ONLY to this temporary schema, not a production constraint.
    if _,err:=e.Pool.Exec(testContext(t),"ALTER TABLE notes ADD CONSTRAINT pz16_injected_check CHECK (title <> '__reject_second__')");err!=nil{t.Fatal(err)}
    at:=time.Now().UTC()
    a:=core.Note{Title:"First",Content:"A",CreatedAt:at}
    b:=core.Note{Title:"__reject_second__",Content:"B",CreatedAt:at}
    err:=e.Store.CreatePair(testContext(t),a,b)
    var pgerr *pgconn.PgError
    if !errors.As(err,&pgerr) || pgerr.Code!="23514"{t.Fatalf("expected injected CHECK failure, got %v",err)}
    if got:=count(t,e);got!=0{t.Fatalf("partial transaction committed %d rows",got)}
    b.Title="Second"
    if err:=e.Store.CreatePair(testContext(t),a,b);err!=nil{t.Fatal(err)}
    if got:=count(t,e);got!=2{t.Fatalf("committed rows=%d want 2",got)}
}
