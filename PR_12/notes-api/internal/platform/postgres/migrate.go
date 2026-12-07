package postgres

import (
    "context"
    "embed"
    "fmt"
    "time"

    "github.com/jackc/pgx/v5/pgxpool"
)

//go:embed migrations/001_notes.sql
var migrationFS embed.FS

// ApplyNotesSchema is an idempotent educational initializer, NOT a versioned migration engine.
// It uses the pool's search_path and does not create/drop any schemas itself.
func ApplyNotesSchema(ctx context.Context,pool *pgxpool.Pool)error{
    script,err:=migrationFS.ReadFile("migrations/001_notes.sql");if err!=nil{return err}
    tx,err:=pool.Begin(ctx);if err!=nil{return err}
    defer func(){cleanup,cancel:=context.WithTimeout(context.Background(),3*time.Second);defer cancel();_ = tx.Rollback(cleanup)}()
    if _,err:=tx.Exec(ctx,string(script));err!=nil{return fmt.Errorf("apply notes schema: %w",err)}
    return tx.Commit(ctx)
}
