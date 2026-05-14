package cache

import (
	"context"
	"time"
)

const DefaultTTL = 5 * time.Minute

// Cache defines generic caching operations.
type Cache interface {
	Get(ctx context.Context, key string) (string, error)
	Set(ctx context.Context, key string, value string, ttl time.Duration) error
	DeleteByPattern(ctx context.Context, pattern string) error
}
