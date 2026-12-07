package repo

import (
    "context"
    "errors"
    "time"

    "github.com/jackc/pgx/v5"
    "github.com/jackc/pgx/v5/pgxpool"
    "example.com/notes-api/internal/core"
)

const noteCols="id,title,content,created_at,updated_at"
type NoteRepoPG struct{pool *pgxpool.Pool}
func NewNoteRepoPG(p *pgxpool.Pool)*NoteRepoPG{return &NoteRepoPG{pool:p}}
func scan(row pgx.Row)(core.Note,error){
    var n core.Note;err:=row.Scan(&n.ID,&n.Title,&n.Content,&n.CreatedAt,&n.UpdatedAt)
    if errors.Is(err,pgx.ErrNoRows){return n,core.ErrNotFound};return n,err
}
func collect(rows pgx.Rows,err error)([]core.Note,error){
    if err!=nil{return nil,err};defer rows.Close()
    out:=make([]core.Note,0)
    for rows.Next(){n,err:=scan(rows);if err!=nil{return nil,err};out=append(out,n)}
    return out,rows.Err()
}
func(r *NoteRepoPG)Create(ctx context.Context,n core.Note)(core.Note,error){
    return scan(r.pool.QueryRow(ctx,"INSERT INTO notes(title,content,created_at) VALUES($1,$2,$3) RETURNING "+noteCols,n.Title,n.Content,n.CreatedAt))
}
// List preserves the PZ11/12 contract (all notes, id ASC). Do not load-test this unbounded legacy method.
func(r *NoteRepoPG)List(ctx context.Context)([]core.Note,error){return collect(r.pool.Query(ctx,"SELECT "+noteCols+" FROM notes ORDER BY id"))}
func(r *NoteRepoPG)ByID(ctx context.Context,id int64)(core.Note,error){return scan(r.pool.QueryRow(ctx,"SELECT "+noteCols+" FROM notes WHERE id=$1",id))}
func(r *NoteRepoPG)Update(ctx context.Context,id int64,in core.NoteUpdate,at time.Time)(core.Note,error){
    return scan(r.pool.QueryRow(ctx,"UPDATE notes SET title=COALESCE($2,title),content=COALESCE($3,content),updated_at=$4 WHERE id=$1 RETURNING "+noteCols,id,in.Title,in.Content,at))
}
func(r *NoteRepoPG)Delete(ctx context.Context,id int64)error{
    tag,err:=r.pool.Exec(ctx,"DELETE FROM notes WHERE id=$1",id);if err!=nil{return err};if tag.RowsAffected()==0{return core.ErrNotFound};return nil
}
func(r *NoteRepoPG)Offset(ctx context.Context,offset,limit int)([]core.Note,error){
    return collect(r.pool.Query(ctx,"SELECT "+noteCols+" FROM notes ORDER BY created_at DESC,id DESC OFFSET $1 LIMIT $2",offset,limit))
}
// Cursor timestamp and id together create a strict total order, even if timestamps tie.
type Cursor struct{CreatedAt time.Time `json:"createdAt"`;ID int64 `json:"id"`}
func(r *NoteRepoPG)Keyset(ctx context.Context,c *Cursor,limit int)([]core.Note,error){
    if c==nil{return collect(r.pool.Query(ctx,"SELECT "+noteCols+" FROM notes ORDER BY created_at DESC,id DESC LIMIT $1",limit))}
    return collect(r.pool.Query(ctx,"SELECT "+noteCols+" FROM notes WHERE (created_at,id)<($1,$2) ORDER BY created_at DESC,id DESC LIMIT $3",c.CreatedAt,c.ID,limit))
}
func(r *NoteRepoPG)Batch(ctx context.Context,ids []int64)([]core.Note,error){
    return collect(r.pool.Query(ctx,"SELECT "+noteCols+" FROM notes WHERE id=ANY($1::bigint[]) ORDER BY id",ids))
}
func(r *NoteRepoPG)Many(ctx context.Context,ids []int64)([]core.Note,error){
    out:=make([]core.Note,0,len(ids))
    for _,id:=range ids{n,err:=r.ByID(ctx,id);if errors.Is(err,core.ErrNotFound){continue};if err!=nil{return nil,err};out=append(out,n)}
    return out,nil
}
func(r *NoteRepoPG)Search(ctx context.Context,q string,limit int)([]core.Note,error){
    return collect(r.pool.Query(ctx,"SELECT "+noteCols+" FROM notes WHERE to_tsvector('simple',title) @@ plainto_tsquery('simple',$1) ORDER BY id LIMIT $2",q,limit))
}

// CreatePair demonstrates one transaction for two related writes. Not exposed over HTTP.
func(r *NoteRepoPG)CreatePair(ctx context.Context,a,b core.Note)(err error){
    tx,err:=r.pool.BeginTx(ctx,pgx.TxOptions{IsoLevel:pgx.ReadCommitted});if err!=nil{return err}
    defer func(){cleanup,cancel:=context.WithTimeout(context.Background(),3*time.Second);defer cancel();_ = tx.Rollback(cleanup)}()
    for _,n:=range []core.Note{a,b}{if _,err=tx.Exec(ctx,"INSERT INTO notes(title,content,created_at) VALUES($1,$2,$3)",n.Title,n.Content,n.CreatedAt);err!=nil{return err}}
    return tx.Commit(ctx)
}
