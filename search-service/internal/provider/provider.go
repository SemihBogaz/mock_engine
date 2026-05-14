package provider

import (
	"context"

	"search-service/internal/domain"
)

// ContentProvider fetches content items from an external source.
type ContentProvider interface {
	Name() string
	Fetch(ctx context.Context) ([]domain.Content, error)
}