package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"search-service/internal/domain"
)

// PostgresProviderRepository implements ProviderRepository using PostgreSQL.
type PostgresProviderRepository struct {
	pool *pgxpool.Pool
}

// NewPostgresProviderRepository creates a new PostgresProviderRepository.
func NewPostgresProviderRepository(pool *pgxpool.Pool) *PostgresProviderRepository {
	return &PostgresProviderRepository{pool: pool}
}

// GetActive returns all providers where active = true.
func (r *PostgresProviderRepository) GetActive(ctx context.Context) ([]domain.Provider, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, name, url, format, active, created_at
		FROM providers
		WHERE active = true
	`)
	if err != nil {
		return nil, fmt.Errorf("get active providers: %w", err)
	}
	defer rows.Close()

	var providers []domain.Provider
	for rows.Next() {
		var p domain.Provider
		if err := rows.Scan(&p.ID, &p.Name, &p.URL, &p.Format, &p.Active, &p.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan provider: %w", err)
		}
		providers = append(providers, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error: %w", err)
	}
	return providers, nil
}
