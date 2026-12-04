package main

import (
    "context"
    "database/sql"
    "fmt"
    "time"

    _ "github.com/jackc/pgx/v5/stdlib"
)

type PoolConfig struct {
    MaxOpen int
    MaxIdle int
    Lifetime time.Duration
}

func defaultPool() PoolConfig { return PoolConfig{10, 5, 30 * time.Minute} }

func openDB(dsn string) (*sql.DB, error) {
    return openDBWithPool(dsn, defaultPool())
}

func openDBWithPool(dsn string, cfg PoolConfig) (*sql.DB, error) {
    db, err := sql.Open("pgx", dsn)
    if err != nil { return nil, fmt.Errorf("sql.Open: %w", err) }
    db.SetMaxOpenConns(cfg.MaxOpen)
    db.SetMaxIdleConns(cfg.MaxIdle)
    db.SetConnMaxLifetime(cfg.Lifetime)
    ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
    defer cancel()
    if err := db.PingContext(ctx); err != nil {
        _ = db.Close()
        return nil, fmt.Errorf("PingContext: %w", err)
    }
    return db, nil
}
