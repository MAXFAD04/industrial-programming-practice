package repo

import (
    "context"
    "fmt"
    "os"
    "testing"
    "time"

    "github.com/jackc/pgx/v5"
    "github.com/jackc/pgx/v5/pgxpool"
    "example.com/notes-api/internal/core"
)
func TestPGIntegration(t *testing.T){
    dsn:=os.Getenv("TEST_DATABASE_URL");if dsn==""{t.Skip("TEST_DATABASE_URL is not set")}
    ctx,cancel:=context.WithTimeout(context.Background(),30*time.Second);defer cancel()
    admin,err:=pgxpool.New(ctx,dsn);if err!=nil{t.Fatal(err)};defer admin.Close()
    schema:=fmt.Sprintf("pz14_test_%d",time.Now().UnixNano());quoted:=pgx.Identifier{schema}.Sanitize()
    if _,err:=admin.Exec(ctx,"CREATE SCHEMA "+quoted);err!=nil{t.Fatal(err)}
    defer func(){cleanup,done:=context.WithTimeout(context.Background(),5*time.Second);defer done();_,_=admin.Exec(cleanup,"DROP SCHEMA "+quoted+" CASCADE")}()
    cfg,err:=pgxpool.ParseConfig(dsn);if err!=nil{t.Fatal(err)}
    cfg.AfterConnect=func(ctx context.Context,c *pgx.Conn)error{_,err:=c.Exec(ctx,"SET search_path TO "+quoted);return err}
    p,err:=pgxpool.NewWithConfig(ctx,cfg);if err!=nil{t.Fatal(err)};defer p.Close()
    if _,err:=p.Exec(ctx,`CREATE TABLE notes(id BIGSERIAL PRIMARY KEY,title TEXT NOT NULL,content TEXT NOT NULL,created_at TIMESTAMPTZ NOT NULL,updated_at TIMESTAMPTZ)`);err!=nil{t.Fatal(err)}
    r:=NewNoteRepoPG(p);now:=time.Now().UTC().Truncate(time.Microsecond)
    for i:=0;i<6;i++{if _,err:=r.Create(ctx,core.Note{Title:"redis",Content:"x",CreatedAt:now});err!=nil{t.Fatal(err)}}
    page,err:=r.Offset(ctx,2,2);if err!=nil{t.Fatal(err)}
    anchor,err:=r.Offset(ctx,1,1);if err!=nil{t.Fatal(err)}
    keyset,err:=r.Keyset(ctx,&Cursor{CreatedAt:anchor[0].CreatedAt,ID:anchor[0].ID},2);if err!=nil{t.Fatal(err)}
    if len(page)!=2 || len(keyset)!=2 || page[0].ID!=keyset[0].ID || page[1].ID!=keyset[1].ID{t.Fatal("offset/keyset disagree on tied timestamps")}
    batch,err:=r.Batch(ctx,[]int64{1,2,3});if err!=nil || len(batch)!=3{t.Fatal(batch,err)}
    many,err:=r.Many(ctx,[]int64{1,2,3});if err!=nil || len(many)!=3{t.Fatal(many,err)}
    title:="changed";got,err:=r.Update(ctx,1,core.NoteUpdate{Title:&title},now.Add(time.Second));if err!=nil || got.Title!=title || got.UpdatedAt==nil{t.Fatal(got,err)}
    if err:=r.Delete(ctx,1);err!=nil{t.Fatal(err)}
}
