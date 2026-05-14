//go:build e2e

package test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"search-service/internal/cache"
	"search-service/internal/domain"
	"search-service/internal/handler"
	"search-service/internal/repository"
	"search-service/internal/scoring"
	syncsvc "search-service/internal/sync"
	"search-service/pkg/migrate"
)

func dbURL() string {
	if v := os.Getenv("TEST_DB_URL"); v != "" {
		return v
	}
	return "postgres://testuser:testpass@localhost:5433/testdb?sslmode=disable"
}

func redisAddr() string {
	if v := os.Getenv("TEST_REDIS_ADDR"); v != "" {
		return v
	}
	return "localhost:6380"
}

// newMockProviderServer returns a test HTTP server serving JSON provider fixture.
func newJSONProviderServer() *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"contents": [
				{"id":"v1","title":"Go Tutorial","type":"video","metrics":{"views":15000,"likes":1200,"duration":"15:30"},"published_at":"2024-03-15T10:00:00Z","tags":["go","programming"]},
				{"id":"v2","title":"Docker Basics","type":"video","metrics":{"views":8000,"likes":600,"duration":"10:00"},"published_at":"2024-02-20T09:00:00Z","tags":["docker","devops"]},
				{"id":"v3","title":"Kubernetes Guide","type":"video","metrics":{"views":5000,"likes":400,"duration":"20:00"},"published_at":"2024-01-10T09:00:00Z","tags":["kubernetes"]},
				{"id":"v4","title":"Go Concurrency","type":"video","metrics":{"views":12000,"likes":900,"duration":"18:00"},"published_at":"2024-03-10T09:00:00Z","tags":["go","concurrency"]}
			]
		}`))
	}))
}

func newXMLProviderServer() *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/xml")
		_, _ = w.Write([]byte(`<?xml version="1.0" encoding="UTF-8"?>
		<feed>
			<items>
				<item><id>v1</id><headline>Docker Advanced</headline><type>video</type><stats><views>22000</views><likes>1800</likes><duration>25:15</duration></stats><publication_date>2024-03-15</publication_date><categories><category>devops</category></categories></item>
				<item><id>v2</id><headline>Clean Architecture</headline><type>video</type><stats><views>10000</views><likes>800</likes><duration>30:00</duration></stats><publication_date>2024-02-15</publication_date><categories><category>architecture</category></categories></item>
				<item><id>a1</id><headline>Clean Architecture in Go</headline><type>article</type><stats><reading_time>8</reading_time><reactions>450</reactions><comments>25</comments></stats><publication_date>2024-03-14</publication_date><categories><category>go</category></categories></item>
				<item><id>a2</id><headline>Microservices Patterns</headline><type>article</type><stats><reading_time>12</reading_time><reactions>300</reactions><comments>15</comments></stats><publication_date>2024-01-20</publication_date><categories><category>architecture</category></categories></item>
			</items>
		</feed>`))
	}))
}

type e2eEnv struct {
	pool        *pgxpool.Pool
	redisClient *redis.Client
	redisCache  cache.Cache
	contentRepo repository.ContentRepository
	providerRepo repository.ProviderRepository
	syncService *syncsvc.SyncService
	router      http.Handler
}

func setupE2E(t *testing.T) *e2eEnv {
	t.Helper()
	ctx := context.Background()

	// DB
	pool, err := pgxpool.New(ctx, dbURL())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}

	if err := pool.Ping(ctx); err != nil {
		t.Fatalf("ping db: %v", err)
	}

	// Migrations
	if err := migrate.Run(dbURL(), "../migrations"); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	// Redis
	rdb := redis.NewClient(&redis.Options{Addr: redisAddr()})
	if err := rdb.Ping(ctx).Err(); err != nil {
		t.Fatalf("ping redis: %v", err)
	}

	// Cleanup before each test
	rdb.FlushDB(ctx)
	pool.Exec(ctx, "DELETE FROM contents")

	redisCache := cache.NewRedisCache(redisAddr())
	contentRepo := repository.NewPostgresContentRepository(pool)
	providerRepo := repository.NewPostgresProviderRepository(pool)
	calculator := scoring.NewCalculator()
	syncSvc := syncsvc.NewSyncService(providerRepo, contentRepo, redisCache, calculator)

	searchHandler := handler.NewSearchHandler(contentRepo, redisCache, syncSvc)
	syncHandler := handler.NewSyncHandler(syncSvc)
	healthHandler := handler.NewHealthHandler(pool, rdb)
	router := handler.NewRouter(searchHandler, syncHandler, healthHandler)

	t.Cleanup(func() {
		pool.Exec(ctx, "DELETE FROM contents")
		rdb.FlushDB(ctx)
		pool.Close()
		rdb.Close()
	})

	return &e2eEnv{
		pool:         pool,
		redisClient:  rdb,
		redisCache:   redisCache,
		contentRepo:  contentRepo,
		providerRepo: providerRepo,
		syncService:  syncSvc,
		router:       router,
	}
}

// seedContents inserts content directly via repository (bypassing sync).
func seedContents(t *testing.T, repo repository.ContentRepository, contents []domain.Content) {
	t.Helper()
	if err := repo.Upsert(context.Background(), contents); err != nil {
		t.Fatalf("seed contents: %v", err)
	}
}

func TestE2E_Health(t *testing.T) {
	env := setupE2E(t)
	srv := httptest.NewServer(env.router)
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/health")
	if err != nil {
		t.Fatalf("health request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected 200, got %d", resp.StatusCode)
	}

	var body map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if body["status"] != "ok" {
		t.Errorf("expected status ok, got %v", body["status"])
	}
}

func TestE2E_Search_CacheMiss_DBHit(t *testing.T) {
	env := setupE2E(t)
	srv := httptest.NewServer(env.router)
	defer srv.Close()

	// Seed directly into DB
	seedContents(t, env.contentRepo, []domain.Content{
		{ProviderID: "provider1", ExternalID: "v1", Title: "Go Tutorial", Type: domain.ContentTypeVideo, Score: 46.3, Views: 15000, Likes: 1200, PublishedAt: time.Now().Add(-3 * 24 * time.Hour), Tags: []string{"go"}},
	})

	resp, err := http.Get(srv.URL + "/api/v1/search?q=go")
	if err != nil {
		t.Fatalf("search request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected 200, got %d", resp.StatusCode)
	}

	var result domain.SearchResult
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if result.TotalCount == 0 {
		t.Error("expected at least 1 result")
	}
}

func TestE2E_Search_CacheHit(t *testing.T) {
	env := setupE2E(t)
	srv := httptest.NewServer(env.router)
	defer srv.Close()

	seedContents(t, env.contentRepo, []domain.Content{
		{ProviderID: "provider1", ExternalID: "v1", Title: "Go Tutorial", Type: domain.ContentTypeVideo, Score: 46.3, Views: 15000, Likes: 1200, PublishedAt: time.Now().Add(-3 * 24 * time.Hour), Tags: []string{"go"}},
	})

	// First request — cache miss, populates cache
	resp1, err := http.Get(srv.URL + "/api/v1/search?q=go")
	if err != nil {
		t.Fatalf("first request: %v", err)
	}
	resp1.Body.Close()

	// Second request — should be cache hit
	resp2, err := http.Get(srv.URL + "/api/v1/search?q=go")
	if err != nil {
		t.Fatalf("second request: %v", err)
	}
	defer resp2.Body.Close()

	if resp2.StatusCode != http.StatusOK {
		t.Errorf("expected 200, got %d", resp2.StatusCode)
	}
}

func TestE2E_Search_InvalidParams(t *testing.T) {
	env := setupE2E(t)
	srv := httptest.NewServer(env.router)
	defer srv.Close()

	cases := []struct {
		url  string
		desc string
	}{
		{srv.URL + "/api/v1/search", "missing q"},
		{srv.URL + "/api/v1/search?q=go&type=podcast", "invalid type"},
		{srv.URL + "/api/v1/search?q=go&limit=200", "limit exceeded"},
	}

	for _, tc := range cases {
		resp, err := http.Get(tc.url)
		if err != nil {
			t.Fatalf("%s: request error: %v", tc.desc, err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusBadRequest {
			t.Errorf("%s: expected 400, got %d", tc.desc, resp.StatusCode)
		}
	}
}

func TestE2E_Sync_WithMockProviders(t *testing.T) {
	jsonSrv := newJSONProviderServer()
	defer jsonSrv.Close()
	xmlSrv := newXMLProviderServer()
	defer xmlSrv.Close()

	env := setupE2E(t)
	ctx := context.Background()

	// Update provider URLs to point at mock servers
	env.pool.Exec(ctx, "UPDATE providers SET url=$1 WHERE name='provider1'", jsonSrv.URL)
	env.pool.Exec(ctx, "UPDATE providers SET url=$1 WHERE name='provider2'", xmlSrv.URL)
	// Flush providers:active cache so updated URLs are picked up
	env.redisClient.Del(ctx, "providers:active")

	srv := httptest.NewServer(env.router)
	defer srv.Close()

	resp, err := http.Post(srv.URL+"/api/v1/sync", "application/json", nil)
	if err != nil {
		t.Fatalf("sync request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected 200, got %d", resp.StatusCode)
	}

	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		t.Fatalf("decode sync response: %v", err)
	}

	// Verify contents in DB
	var count int64
	env.pool.QueryRow(ctx, "SELECT COUNT(*) FROM contents").Scan(&count)
	if count < 8 {
		t.Errorf("expected at least 8 contents in DB, got %d", count)
	}
}