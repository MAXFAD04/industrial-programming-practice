package config

import (
    "errors"
    "fmt"
    "os"
    "strconv"
    "time"
)

type Config struct {
    Addr string
    JWTSecret []byte
    AccessTTL time.Duration
    RefreshTTL time.Duration
}

func duration(key, alias, def string) (time.Duration, error) {
    raw := os.Getenv(key)
    if raw == "" && alias != "" { raw = os.Getenv(alias) }
    if raw == "" { raw = def }
    d, err := time.ParseDuration(raw)
    if err != nil { return 0, fmt.Errorf("%s: %w", key, err) }
    return d, nil
}

func Load() (Config, error) {
    secret := os.Getenv("JWT_SECRET")
    if len(secret) < 32 {
        return Config{}, errors.New("JWT_SECRET is required and must be at least 32 bytes for HS256")
    }
    access, err := duration("ACCESS_TTL", "JWT_TTL", "15m")
    if err != nil { return Config{}, err }
    refresh, err := duration("REFRESH_TTL", "", "168h")
    if err != nil { return Config{}, err }
    if access <= 0 || access > 24*time.Hour { return Config{}, errors.New("ACCESS_TTL must be >0 and <=24h") }
    if refresh <= access || refresh > 30*24*time.Hour { return Config{}, errors.New("REFRESH_TTL must exceed ACCESS_TTL and be <=720h") }
    addr := os.Getenv("APP_ADDR")
    if addr == "" {
        if port := os.Getenv("APP_PORT"); port != "" {
            n, err := strconv.Atoi(port)
            if err != nil || n < 1 || n > 65535 { return Config{}, errors.New("APP_PORT must be an integer from 1 to 65535") }
            addr = "127.0.0.1:" + port
        } else {
            addr = "127.0.0.1:8080"
        }
    }
    return Config{Addr: addr, JWTSecret: []byte(secret), AccessTTL: access, RefreshTTL: refresh}, nil
}
