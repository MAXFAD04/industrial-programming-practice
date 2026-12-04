package main

import (
    "context"
    "database/sql"
    "errors"
    "flag"
    "fmt"
    "log"
    "os"
    "time"
)

func printTasks(label string, tasks []Task) {
    fmt.Println("=== " + label + " ===")
    for _, t := range tasks {
        fmt.Printf("#%d | %s | done=%v | %s\n", t.ID, t.Title, t.Done,
            t.CreatedAt.Format(time.RFC3339))
    }
    fmt.Printf("Rows: %d\n", len(tasks))
}

func runDemo(dsn string) error {
    db, err := openDB(dsn)
    if err != nil { return err }
    defer db.Close()
    log.Print("Connected to PostgreSQL")
    repo := NewRepo(db)
    firstID := 0
    for _, title := range []string{"Сделать ПЗ №5", "Купить кофе", "Проверить отчёты"} {
        ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
        id, err := repo.CreateTask(ctx, title)
        cancel()
        if err != nil { return err }
        if firstID == 0 { firstID = id }
        log.Printf("Inserted task id=%d (%s)", id, title)
    }
    ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
    tasks, err := repo.ListTasks(ctx)
    cancel()
    if err != nil { return err }
    printTasks("Tasks before CreateMany", tasks)

    for _, done := range []bool{false, true} {
        ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
        tasks, err := repo.ListDone(ctx, done)
        cancel()
        if err != nil { return err }
        printTasks(fmt.Sprintf("ListDone(%v)", done), tasks)
    }
    ctx, cancel = context.WithTimeout(context.Background(), 3*time.Second)
    found, err := repo.FindByID(ctx, firstID)
    cancel()
    if err != nil { return err }
    fmt.Printf("FindByID(%d): %+v\n", firstID, *found)

    ctx, cancel = context.WithTimeout(context.Background(), 3*time.Second)
    _, err = repo.FindByID(ctx, -1)
    cancel()
    if !errors.Is(err, sql.ErrNoRows) { return fmt.Errorf("expected ErrNoRows, got %v", err) }
    fmt.Println("FindByID(-1): sql.ErrNoRows (expected)")

    ctx, cancel = context.WithTimeout(context.Background(), 5*time.Second)
    err = repo.CreateMany(ctx, []string{"Пакетная задача A", "Пакетная задача B"})
    cancel()
    if err != nil { return err }
    fmt.Println("CreateMany: committed 2 tasks")

    ctx, cancel = context.WithTimeout(context.Background(), 3*time.Second)
    tasks, err = repo.ListTasks(ctx)
    cancel()
    if err != nil { return err }
    printTasks("Tasks after CreateMany", tasks)
    fmt.Printf("Pool configuration: maxOpen=10 maxIdle=5 lifetime=30m; stats=%+v\n", db.Stats())
    return nil
}

func run() error {
    bench := flag.Bool("bench", false, "run synthetic pool experiment instead of inserting demo tasks")
    benchOut := flag.String("bench-out", "pool-results.csv", "CSV output for pool experiment")
    flag.Parse()
    dsn := os.Getenv("DATABASE_URL")
    if dsn == "" { return errors.New("DATABASE_URL is required; see README.md or scripts/set-db-env.ps1") }
    if *bench { return runPoolExperiment(dsn, *benchOut) }
    return runDemo(dsn)
}

func main() {
    if err := run(); err != nil { log.Print(err); os.Exit(1) }
}
