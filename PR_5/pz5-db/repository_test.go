package main

import (
    "context"
    "database/sql"
    "errors"
    "os"
    "strings"
    "testing"
    "time"
)

func TestRepositoryIntegration(t *testing.T) {
    dsn := os.Getenv("TEST_DATABASE_URL")
    if dsn == "" { t.Skip("set TEST_DATABASE_URL to a prepared separate test database") }
    db, err := openDB(dsn)
    if err != nil { t.Fatal(err) }
    t.Cleanup(func() { _ = db.Close() })
    repo := NewRepo(db)
    ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
    defer cancel()
    marker := "pz5 integration " + time.Now().Format("20060102150405.000000000")
    t.Cleanup(func() {
        // Delete only the unique marker values inserted by this test.
        cleanup, stop := context.WithTimeout(context.Background(), 5*time.Second)
        defer stop()
        if _, err := db.ExecContext(cleanup, `DELETE FROM public.tasks WHERE title=$1 OR title=$2 OR title=$3`,
            marker, marker+" A", marker+" B"); err != nil { t.Logf("cleanup: %v", err) }
    })
    id, err := repo.CreateTask(ctx, marker)
    if err != nil { t.Fatal(err) }
    found, err := repo.FindByID(ctx, id)
    if err != nil || found.Title != marker || found.Done { t.Fatalf("found=%+v err=%v", found, err) }
    if _, err := repo.FindByID(ctx, -1); !errors.Is(err, sql.ErrNoRows) { t.Fatalf("want ErrNoRows, got %v", err) }
    if err := repo.CreateMany(ctx, []string{marker+" A", " "}); err == nil { t.Fatal("expected rollback") }
    var count int
    if err := db.QueryRowContext(ctx, `SELECT count(*) FROM public.tasks WHERE title=$1`, marker+" A").Scan(&count); err != nil { t.Fatal(err) }
    if count != 0 { t.Fatal("partial insert survived rollback") }
    if err := repo.CreateMany(ctx, []string{marker+" A", marker+" B"}); err != nil { t.Fatal(err) }
    tasks, err := repo.ListDone(ctx, false)
    if err != nil { t.Fatal(err) }
    seen := 0
    for _, task := range tasks { if strings.HasPrefix(task.Title, marker) { seen++ } }
    if seen != 3 { t.Fatalf("want 3 marker tasks, got %d", seen) }
    if _, err := db.ExecContext(ctx, `UPDATE public.tasks SET done=$1 WHERE id=$2`, true, id); err != nil { t.Fatal(err) }
    tasks, err = repo.ListDone(ctx, true)
    if err != nil { t.Fatal(err) }
    seen = 0
    for _, task := range tasks { if task.ID == id { seen++ } }
    if seen != 1 { t.Fatal("ListDone(true) did not find updated task") }
}
