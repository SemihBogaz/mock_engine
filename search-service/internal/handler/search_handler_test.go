package handler_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"

	"search-service/internal/cache"
	"search-service/internal/domain"
	"search-service/internal/handler"
	"search-service/internal/sync"
)

// --- mocks ---

type mockContentRepo struct {
	contents  []domain.Content
	callCount int
}

func (m *mockContentRepo) Upsert(_ context.Context, c []domain.Content) error {
	m.contents = append(m.contents, c...)
	return nil
}

func (m *mockContentRepo) Search(_ context.Context, p domain.SearchParams) (domain.SearchResult, error) {
	m.callCount++
	var items []domain.Content
	for _, c := range m.contents {
		if p.Type == "" || c.Type == p.Type {
			items = append(items, c)
		}
	}
	return domain.SearchResult{Items: items, TotalCount: int64(len(items)), Page: p.Page, Limit: p.Limit}, nil
}

func (m *mockContentRepo) FindByID(_ context.Context, id int64) (*domain.Content, error) {
	for _, c := range m.contents {
		if c.ID == id {
			return &c, nil
		}
	}
	return nil, domain.ErrNotFound
}

func (m *mockContentRepo) IsEmpty(_ context.Context) (bool, error) {
	return len(m.contents) == 0, nil
}

type mockSyncer struct {
	called   bool
	injectFn func(repo *mockContentRepo)
	repo     *mockContentRepo
}

func (m *mockSyncer) FetchAndStore(_ context.Context) (sync.SyncResult, error) {
	m.called = true
	if m.injectFn != nil {
		m.injectFn(m.repo)
	}
	return sync.SyncResult{}, nil
}

type mockCache struct {
	store map[string]string
}

func newMockCache() *mockCache { return &mockCache{store: map[string]string{}} }

func (m *mockCache) Get(_ context.Context, key string) (string, error) {
	v, ok := m.store[key]
	if !ok {
		return "", redis.Nil
	}
	return v, nil
}

func (m *mockCache) Set(_ context.Context, key string, value string, _ time.Duration) error {
	m.store[key] = value
	return nil
}

func (m *mockCache) DeleteByPattern(_ context.Context, _ string) error { return nil }

// compile-time assertions
var _ cache.Cache = (*mockCache)(nil)

// --- helpers ---

func newSearchRequest(q, typ, sort string) *http.Request {
	url := "/api/v1/search?q=" + q
	if typ != "" {
		url += "&type=" + typ
	}
	if sort != "" {
		url += "&sort=" + sort
	}
	r := httptest.NewRequest(http.MethodGet, url, nil)
	return r
}

// --- tests ---

func TestHandleSearch_CacheHit(t *testing.T) {
	repo := &mockContentRepo{}
	c := newMockCache()
	syncer := &mockSyncer{repo: repo}
	h := handler.NewSearchHandler(repo, c, syncer)

	// pre-populate cache
	cached := `{"items":[],"total_count":0,"page":1,"limit":20}`
	c.store["search:go::score:1:20"] = cached

	w := httptest.NewRecorder()
	h.HandleSearch(w, newSearchRequest("go", "", ""))

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
	if repo.callCount != 0 {
		t.Error("expected DB not to be called on cache hit")
	}
}

func TestHandleSearch_CacheMiss_DBHit(t *testing.T) {
	repo := &mockContentRepo{
		contents: []domain.Content{
			{ID: 1, Title: "Go Tutorial", Type: domain.ContentTypeVideo, PublishedAt: time.Now()},
		},
	}
	c := newMockCache()
	syncer := &mockSyncer{repo: repo}
	h := handler.NewSearchHandler(repo, c, syncer)

	w := httptest.NewRecorder()
	h.HandleSearch(w, newSearchRequest("go", "", ""))

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
	if syncer.called {
		t.Error("expected sync NOT to be called when DB has data")
	}

	var result domain.SearchResult
	if err := json.NewDecoder(w.Body).Decode(&result); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if result.TotalCount != 1 {
		t.Errorf("expected 1 result, got %d", result.TotalCount)
	}
}

func TestHandleSearch_CacheMiss_DBEmpty_TriggersSync(t *testing.T) {
	repo := &mockContentRepo{}
	c := newMockCache()
	syncer := &mockSyncer{
		repo: repo,
		injectFn: func(r *mockContentRepo) {
			r.contents = []domain.Content{
				{ID: 1, Title: "Go Tutorial", Type: domain.ContentTypeVideo, PublishedAt: time.Now()},
			}
		},
	}
	h := handler.NewSearchHandler(repo, c, syncer)

	w := httptest.NewRecorder()
	h.HandleSearch(w, newSearchRequest("go", "", ""))

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
	if !syncer.called {
		t.Error("expected sync to be called when DB is empty")
	}
}

func TestHandleSearch_MissingQuery(t *testing.T) {
	repo := &mockContentRepo{}
	h := handler.NewSearchHandler(repo, newMockCache(), &mockSyncer{repo: repo})

	r := httptest.NewRequest(http.MethodGet, "/api/v1/search", nil)
	w := httptest.NewRecorder()
	h.HandleSearch(w, r)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestHandleSearch_InvalidType(t *testing.T) {
	repo := &mockContentRepo{}
	h := handler.NewSearchHandler(repo, newMockCache(), &mockSyncer{repo: repo})

	w := httptest.NewRecorder()
	h.HandleSearch(w, newSearchRequest("go", "podcast", ""))

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestHandleSearch_LimitExceeded(t *testing.T) {
	repo := &mockContentRepo{}
	h := handler.NewSearchHandler(repo, newMockCache(), &mockSyncer{repo: repo})

	r := httptest.NewRequest(http.MethodGet, "/api/v1/search?q=go&limit=200", nil)
	w := httptest.NewRecorder()
	h.HandleSearch(w, r)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}