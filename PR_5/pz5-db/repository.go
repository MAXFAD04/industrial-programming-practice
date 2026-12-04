package main

import (
    "context"
    "database/sql"
    "errors"
    "fmt"
    "strings"
    "time"
)

type Task struct {
    ID int
    Title string
    Done bool
    CreatedAt time.Time
}

type Repo struct { DB *sql.DB }
func NewRepo(db *sql.DB) *Repo { return &Repo{DB: db} }

func (r *Repo) CreateTask(ctx context.Context, title string) (int, error) {
    title = strings.TrimSpace(title)
    if title == "" { return 0, errors.New("title is required") }
    var id int
    const q = `INSERT INTO public.tasks (title) VALUES ($1) RETURNING id`
    if err := r.DB.QueryRowContext(ctx, q, title).Scan(&id); err != nil {
        return 0, fmt.Errorf("insert task: %w", err)
    }
    return id, nil
}

func (r *Repo) ListTasks(ctx context.Context) ([]Task, error) {
    rows, err := r.DB.QueryContext(ctx,
        `SELECT id, title, done, created_at FROM public.tasks ORDER BY id`)
    if err != nil { return nil, fmt.Errorf("list tasks: %w", err) }
    return scanTasks(rows)
}

func (r *Repo) ListDone(ctx context.Context, done bool) ([]Task, error) {
    rows, err := r.DB.QueryContext(ctx,
        `SELECT id, title, done, created_at FROM public.tasks WHERE done=$1 ORDER BY id`, done)
    if err != nil { return nil, fmt.Errorf("list done: %w", err) }
    return scanTasks(rows)
}

func scanTasks(rows *sql.Rows) ([]Task, error) {
    defer rows.Close()
    out := make([]Task, 0)
    for rows.Next() {
        var t Task
        if err := rows.Scan(&t.ID, &t.Title, &t.Done, &t.CreatedAt); err != nil {
            return nil, fmt.Errorf("scan task: %w", err)
        }
        out = append(out, t)
    }
    if err := rows.Err(); err != nil { return nil, fmt.Errorf("iterate tasks: %w", err) }
    return out, nil
}

func (r *Repo) FindByID(ctx context.Context, id int) (*Task, error) {
    var t Task
    err := r.DB.QueryRowContext(ctx,
        `SELECT id, title, done, created_at FROM public.tasks WHERE id=$1`, id).
        Scan(&t.ID, &t.Title, &t.Done, &t.CreatedAt)
    if err != nil { return nil, fmt.Errorf("find task %d: %w", id, err) }
    return &t, nil
}

// CreateMany commits all titles together; an invalid title inside the loop
// demonstrates rollback of earlier inserts in the same transaction.
func (r *Repo) CreateMany(ctx context.Context, titles []string) error {
    tx, err := r.DB.BeginTx(ctx, nil)
    if err != nil { return fmt.Errorf("begin: %w", err) }
    defer tx.Rollback()
    const q = `INSERT INTO public.tasks (title) VALUES ($1)`
    for i, title := range titles {
        title = strings.TrimSpace(title)
        if title == "" { return fmt.Errorf("title %d is empty", i+1) }
        if _, err := tx.ExecContext(ctx, q, title); err != nil {
            return fmt.Errorf("insert title %d: %w", i+1, err)
        }
    }
    if err := tx.Commit(); err != nil { return fmt.Errorf("commit: %w", err) }
    return nil
}
