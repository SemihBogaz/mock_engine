package repository_test

import (
	"context"
	"testing"
	"time"

	"search-service/internal/domain"
	"search-service/internal/repository"
)

// mockContentRepository is a test double that implements ContentRepository.
type mockContentRepository struct {
	contents []domain.Content
}

func (m *mockContentRepository) Upsert(_ context.Context, contents []domain.Content) error {
	m.contents = append(m.contents, contents...)
	return nil
}

func (m *mockContentRepository) Search(_ context.Context, params domain.SearchParams) (domain.SearchResult, error) {
	var items []domain.Content
	for _, c := range m.contents {
		if params.Type == "" || c.Type == params.Type {
			items = append(items, c)
		}
	}
	return domain.SearchResult{
		Items:      items,
		TotalCount: int64(len(items)),
		Page:       params.Page,
		Limit:      params.Limit,
	}, nil
}

func (m *mockContentRepository) FindByID(_ context.Context, id int64) (*domain.Content, error) {
	for _, c := range m.contents {
		if c.ID == id {
			return &c, nil
		}
	}
	return nil, domain.ErrNotFound
}

func (m *mockContentRepository) IsEmpty(_ context.Context) (bool, error) {
	return len(m.contents) == 0, nil
}

// Compile-time assertion: mockContentRepository satisfies ContentRepository.
var _ repository.ContentRepository = (*mockContentRepository)(nil)

// mockProviderRepository is a test double that implements ProviderRepository.
type mockProviderRepository struct {
	providers []domain.Provider
}

func (m *mockProviderRepository) GetActive(_ context.Context) ([]domain.Provider, error) {
	return m.providers, nil
}

// Compile-time assertion: mockProviderRepository satisfies ProviderRepository.
var _ repository.ProviderRepository = (*mockProviderRepository)(nil)

func TestMockContentRepository_Upsert(t *testing.T) {
	repo := &mockContentRepository{}
	ctx := context.Background()

	contents := []domain.Content{
		{ID: 1, ExternalID: "v1", ProviderID: "provider1", Title: "Go Tutorial", Type: domain.ContentTypeVideo, PublishedAt: time.Now()},
		{ID: 2, ExternalID: "a1", ProviderID: "provider2", Title: "Go Article", Type: domain.ContentTypeArticle, PublishedAt: time.Now()},
	}

	if err := repo.Upsert(ctx, contents); err != nil {
		t.Fatalf("Upsert failed: %v", err)
	}

	if len(repo.contents) != 2 {
		t.Errorf("expected 2 contents, got %d", len(repo.contents))
	}
}

func TestMockContentRepository_Search_FilterByType(t *testing.T) {
	repo := &mockContentRepository{
		contents: []domain.Content{
			{ID: 1, Type: domain.ContentTypeVideo},
			{ID: 2, Type: domain.ContentTypeArticle},
			{ID: 3, Type: domain.ContentTypeVideo},
		},
	}
	ctx := context.Background()

	result, err := repo.Search(ctx, domain.SearchParams{Type: domain.ContentTypeVideo, Page: 1, Limit: 10})
	if err != nil {
		t.Fatalf("Search failed: %v", err)
	}
	if result.TotalCount != 2 {
		t.Errorf("expected 2 videos, got %d", result.TotalCount)
	}
}

func TestMockContentRepository_IsEmpty(t *testing.T) {
	repo := &mockContentRepository{}
	ctx := context.Background()

	empty, err := repo.IsEmpty(ctx)
	if err != nil {
		t.Fatalf("IsEmpty failed: %v", err)
	}
	if !empty {
		t.Error("expected empty repository")
	}

	repo.contents = append(repo.contents, domain.Content{ID: 1})
	empty, err = repo.IsEmpty(ctx)
	if err != nil {
		t.Fatalf("IsEmpty failed: %v", err)
	}
	if empty {
		t.Error("expected non-empty repository")
	}
}

func TestMockContentRepository_FindByID_NotFound(t *testing.T) {
	repo := &mockContentRepository{}
	ctx := context.Background()

	_, err := repo.FindByID(ctx, 999)
	if err != domain.ErrNotFound {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestMockProviderRepository_GetActive(t *testing.T) {
	repo := &mockProviderRepository{
		providers: []domain.Provider{
			{ID: 1, Name: "provider1", Format: "json", Active: true},
			{ID: 2, Name: "provider2", Format: "xml", Active: true},
		},
	}
	ctx := context.Background()

	providers, err := repo.GetActive(ctx)
	if err != nil {
		t.Fatalf("GetActive failed: %v", err)
	}
	if len(providers) != 2 {
		t.Errorf("expected 2 providers, got %d", len(providers))
	}
}
