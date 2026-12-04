package db

import (
    "context"
    "database/sql"
    "errors"
    "log"
    "os"
    "time"

    "gorm.io/driver/postgres"
    "gorm.io/gorm"
    "gorm.io/gorm/logger"
)

func Connect(dsn string) (*gorm.DB, *sql.DB, error) {
    if dsn == "" { return nil, nil, errors.New("DB_DSN is empty") }
    sqlLogger := logger.New(log.New(os.Stderr, "gorm ", log.LstdFlags), logger.Config{
        SlowThreshold: time.Second,
        LogLevel: logger.Warn,
        IgnoreRecordNotFoundError: true,
        ParameterizedQueries: true,
    })
    d, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
        TranslateError: true,
        DisableAutomaticPing: true,
        Logger: sqlLogger,
    })
    if err != nil { return nil, nil, err }
    pool, err := d.DB()
    if err != nil { return nil, nil, err }
    pool.SetMaxOpenConns(20)
    pool.SetMaxIdleConns(10)
    pool.SetConnMaxLifetime(time.Hour)
    ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
    defer cancel()
    if err := pool.PingContext(ctx); err != nil {
        _ = pool.Close()
        return nil, nil, err
    }
    return d, pool, nil
}
