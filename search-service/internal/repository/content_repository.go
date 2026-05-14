package repository

import (
	"context"

	"search-service/internal/domain"
)

// ContentRepository defines persistence operations for content items.
type ContentRepository interface {
	Upsert(ctx context.Context, contents []domain.Content) error
	Search(ctx context.Context, params domain.SearchParams) (domain.SearchResult, error)
	FindByID(ctx context.Context, id int64) (*domain.Content, error)
	IsEmpty(ctx context.Context) (bool, error)
}
