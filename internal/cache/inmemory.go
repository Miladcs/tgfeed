package cache

import (
    "context"
    "time"

    gcache "github.com/patrickmn/go-cache"
)

type InMemoryCache struct {
    cache *gcache.Cache
}

func NewInMemoryCache(defaultExpiration, cleanupInterval time.Duration) *InMemoryCache {
    return &InMemoryCache{
        cache: gcache.New(defaultExpiration, cleanupInterval),
    }
}

func (c *InMemoryCache) Get(_ context.Context, key string) (string, error) {
    val, found := c.cache.Get(key)
    if !found {
        return "", nil // Cache miss
    }
    strVal, ok := val.(string)
    if !ok {
        return "", nil // Treat type assertion failure as miss
    }
    return strVal, nil
}

func (c *InMemoryCache) Set(_ context.Context, key string, value string, ttl time.Duration) error {
    c.cache.Set(key, value, ttl)
    return nil
}