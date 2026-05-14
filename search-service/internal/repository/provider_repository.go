package repository

import (
	"context"

	"search-service/internal/domain"
)

// ProviderRepository defines persistence operations for providers.
type ProviderRepository interface {
	GetActive(ctx context.Context) ([]domain.Provider, error)
}
