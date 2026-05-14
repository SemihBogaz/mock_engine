package cache_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"

	"search-service/internal/cache"
)

func newTestCache(t *testing.T) (*cache.RedisCache, *miniredis.Miniredis) {
	t.Helper()
	mr, err := miniredis.Run()
	if err != nil {
		t.Fatalf("miniredis.Run: %v", err)
	}
	c := cache.NewRedisCache(mr.Addr())
	return c, mr
}

func TestRedisCache_SetAndGet(t *testing.T) {
	c, mr := newTestCache(t)
	defer mr.Close()

	ctx := context.Background()

	if err := c.Set(ctx, "foo", "bar", time.Minute); err != nil {
		t.Fatalf("Set failed: %v", err)
	}

	val, err := c.Get(ctx, "foo")
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}
	if val != "bar" {
		t.Errorf("expected 'bar', got %q", val)
	}
}

func TestRedisCache_Get_Miss(t *testing.T) {
	c, mr := newTestCache(t)
	defer mr.Close()

	ctx := context.Background()

	_, err := c.Get(ctx, "nonexistent")
	if err == nil {
		t.Fatal("expected error on cache miss, got nil")
	}
	if !isRedisNil(err) {
		t.Errorf("expected redis.Nil, got %v", err)
	}
}

func TestRedisCache_DeleteByPattern(t *testing.T) {
	c, mr := newTestCache(t)
	defer mr.Close()

	ctx := context.Background()

	keys := []string{"search:go:video:score:1:10", "search:go::score:1:10", "providers:active"}
	for _, k := range keys {
		if err := c.Set(ctx, k, "v", time.Minute); err != nil {
			t.Fatalf("Set %q failed: %v", k, err)
		}
	}

	if err := c.DeleteByPattern(ctx, "search:*"); err != nil {
		t.Fatalf("DeleteByPattern failed: %v", err)
	}

	// search keys must be gone
	for _, k := range keys[:2] {
		_, err := c.Get(ctx, k)
		if err == nil || !isRedisNil(err) {
			t.Errorf("key %q should be deleted", k)
		}
	}

	// providers:active must still exist
	val, err := c.Get(ctx, "providers:active")
	if err != nil {
		t.Errorf("providers:active should still exist: %v", err)
	}
	if val != "v" {
		t.Errorf("unexpected value %q", val)
	}
}

func TestRedisCache_TTLExpiry(t *testing.T) {
	c, mr := newTestCache(t)
	defer mr.Close()

	ctx := context.Background()

	if err := c.Set(ctx, "ttl-key", "value", time.Second); err != nil {
		t.Fatalf("Set failed: %v", err)
	}

	mr.FastForward(2 * time.Second)

	_, err := c.Get(ctx, "ttl-key")
	if err == nil || !isRedisNil(err) {
		t.Error("expected key to be expired")
	}
}

func isRedisNil(err error) bool {
	return errors.Is(err, redis.Nil)
}
