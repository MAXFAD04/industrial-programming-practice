package cache

import (
    "context"
    "errors"
    "time"

    "github.com/redis/go-redis/v9"
)

// ErrMiss is different from connection, command and permission errors.
var ErrMiss = redis.Nil

type Cache struct {
    rdb *redis.Client
    prefix string
}

func New(addr, password, prefix string) *Cache {
    return &Cache{rdb: redis.NewClient(&redis.Options{
        Addr: addr, Password: password, DB: 0,
        DialTimeout: time.Second, ReadTimeout: time.Second, WriteTimeout: time.Second,
        MaxRetries: -1, ContextTimeoutEnabled: true,
    }), prefix: prefix}
}
func (c *Cache) Close() error { return c.rdb.Close() }
func (c *Cache) Ping(ctx context.Context) error { return c.rdb.Ping(ctx).Err() }
func (c *Cache) Set(ctx context.Context, key, value string, ttl time.Duration) error {
    if ttl <= 0 { return errors.New("cache TTL must be positive") }
    return c.rdb.Set(ctx, c.prefix+key, value, ttl).Err()
}
func (c *Cache) Get(ctx context.Context, key string) (string, error) {
    return c.rdb.Get(ctx, c.prefix+key).Result()
}
// TTL returns Redis integer seconds, including -1 (no expiry), -2 (absent).
// Do avoids exposing special duration sentinel units used by client versions.
func (c *Cache) TTL(ctx context.Context, key string) (int64, error) {
    return c.rdb.Do(ctx, "TTL", c.prefix+key).Int64()
}
