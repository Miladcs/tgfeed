package cache

import (
    "context"
    "time"
)

// Cache defines the methods needed for getting/setting with TTL support.
type Cache interface {
    Get(ctx context.Context, key string) (string, error)
    Set(ctx context.Context, key string, value string, ttl time.Duration) error
}