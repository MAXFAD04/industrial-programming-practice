package main

import (
    "context"
    "encoding/csv"
    "fmt"
    "os"
    "strconv"
    "sync"
    "sync/atomic"
    "time"
)

func runPoolExperiment(dsn, output string) error {
    profiles := []PoolConfig{
        {1, 1, 30*time.Minute},
        {5, 5, 30*time.Minute},
        {10, 5, 30*time.Minute},
        {10, 0, 30*time.Minute},
        {5, 5, 100*time.Millisecond},
    }
    file, err := os.Create(output)
    if err != nil { return err }
    defer file.Close()
    writer := csv.NewWriter(file)
    if err := writer.Write([]string{"repeat", "max_open", "max_idle", "lifetime_ms", "workers", "requests",
        "elapsed_ms", "requests_per_second", "errors", "wait_count", "wait_ms", "open_end", "idle_end",
        "max_idle_closed", "max_lifetime_closed"}); err != nil { return err }
    const workers, requests = 10, 100
    for repeat := 1; repeat <= 3; repeat++ {
        for _, cfg := range profiles {
            db, err := openDBWithPool(dsn, cfg)
            if err != nil { return err }
            before := db.Stats()
            var failed atomic.Int64
            jobs := make(chan int, requests)
            for i := 0; i < requests; i++ { jobs <- i }
            close(jobs)
            startGate := make(chan struct{})
            var wg sync.WaitGroup
            for i := 0; i < workers; i++ {
                wg.Add(1)
                go func() {
                    defer wg.Done()
                    <-startGate
                    for range jobs {
                        ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
                        var one int
                        err := db.QueryRowContext(ctx, `SELECT 1 FROM pg_sleep($1)`, 0.02).Scan(&one)
                        cancel()
                        if err != nil || one != 1 { failed.Add(1) }
                    }
                }()
            }
            start := time.Now()
            close(startGate)
            wg.Wait()
            elapsed := time.Since(start)
            after := db.Stats()
            _ = db.Close()
            row := []string{
                strconv.Itoa(repeat), strconv.Itoa(cfg.MaxOpen), strconv.Itoa(cfg.MaxIdle),
                strconv.FormatInt(cfg.Lifetime.Milliseconds(), 10), strconv.Itoa(workers), strconv.Itoa(requests),
                fmt.Sprintf("%.3f", float64(elapsed.Microseconds())/1000),
                fmt.Sprintf("%.3f", float64(requests)/elapsed.Seconds()), strconv.FormatInt(failed.Load(), 10),
                strconv.FormatInt(after.WaitCount-before.WaitCount, 10),
                fmt.Sprintf("%.3f", float64((after.WaitDuration-before.WaitDuration).Microseconds())/1000),
                strconv.Itoa(after.OpenConnections), strconv.Itoa(after.Idle),
                strconv.FormatInt(after.MaxIdleClosed-before.MaxIdleClosed, 10),
                strconv.FormatInt(after.MaxLifetimeClosed-before.MaxLifetimeClosed, 10),
            }
            if err := writer.Write(row); err != nil { return err }
            fmt.Printf("repeat=%d open=%d idle=%d life=%s elapsed=%s errors=%d waits=%d\n",
                repeat, cfg.MaxOpen, cfg.MaxIdle, cfg.Lifetime, elapsed, failed.Load(), after.WaitCount-before.WaitCount)
        }
    }
    writer.Flush()
    if err := writer.Error(); err != nil { return err }
    fmt.Println("Pool experiment saved to", output)
    return nil
}
