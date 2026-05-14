package repository

import (
	"context"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"

	"search-service/internal/domain"
)

// PostgresContentRepository implements ContentRepository using PostgreSQL.
type PostgresContentRepository struct {
	pool *pgxpool.Pool
}

// NewPostgresContentRepository creates a new PostgresContentRepository.
func NewPostgresContentRepository(pool *pgxpool.Pool) *PostgresContentRepository {
	return &PostgresContentRepository{pool: pool}
}

// Upsert inserts or updates a batch of content items.
func (r *PostgresContentRepository) Upsert(ctx context.Context, contents []domain.Content) error {
	for _, c := range contents {
		_, err := r.pool.Exec(ctx, `
			INSERT INTO contents
				(external_id, provider_id, title, type, views, likes, duration,
				 reading_time, reactions, tags, published_at, score, updated_at)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,NOW())
			ON CONFLICT (provider_id, external_id) DO UPDATE SET
				title        = EXCLUDED.title,
				type         = EXCLUDED.type,
				views        = EXCLUDED.views,
				likes        = EXCLUDED.likes,
				duration     = EXCLUDED.duration,
				reading_time = EXCLUDED.reading_time,
				reactions    = EXCLUDED.reactions,
				tags         = EXCLUDED.tags,
				published_at = EXCLUDED.published_at,
				score        = EXCLUDED.score,
				updated_at   = NOW()
		`,
			c.ExternalID, c.ProviderID, c.Title, string(c.Type),
			c.Views, c.Likes, c.Duration,
			c.ReadingTime, c.Reactions, c.Tags,
			c.PublishedAt, c.Score,
		)
		if err != nil {
			return fmt.Errorf("upsert content %s: %w", c.ExternalID, err)
		}
	}
	return nil
}

// Search returns paginated content matching the given parameters.
func (r *PostgresContentRepository) Search(ctx context.Context, params domain.SearchParams) (domain.SearchResult, error) {
	whereClauses := []string{}
	whereArgs := []any{}
	idx := 1

	if params.Query != "" {
		whereClauses = append(whereClauses, fmt.Sprintf("to_tsvector('english', title) @@ plainto_tsquery('english', $%d)", idx))
		whereArgs = append(whereArgs, params.Query)
		idx++
	}
	if params.Type != "" {
		whereClauses = append(whereClauses, fmt.Sprintf("type = $%d", idx))
		whereArgs = append(whereArgs, string(params.Type))
		idx++
	}

	whereSQL := ""
	if len(whereClauses) > 0 {
		whereSQL = "WHERE " + strings.Join(whereClauses, " AND ")
	}

	// COUNT uses only WHERE args
	var total int64
	countSQL := fmt.Sprintf("SELECT COUNT(*) FROM contents %s", whereSQL)
	if err := r.pool.QueryRow(ctx, countSQL, whereArgs...).Scan(&total); err != nil {
		return domain.SearchResult{}, fmt.Errorf("count search: %w", err)
	}

	// Build ORDER BY — may add an extra arg for relevance ranking
	orderArgs := append([]any{}, whereArgs...)
	orderBy := "score DESC"
	if params.Sort == "relevance" && params.Query != "" {
		orderBy = fmt.Sprintf("ts_rank(to_tsvector('english', title), plainto_tsquery('english', $%d)) DESC", idx)
		orderArgs = append(orderArgs, params.Query)
		idx++
	}

	offset := (params.Page - 1) * params.Limit
	limitIdx := idx
	offsetIdx := idx + 1
	queryArgs := append(orderArgs, params.Limit, offset)

	rows, err := r.pool.Query(ctx, fmt.Sprintf(`
		SELECT id, external_id, provider_id, title, type,
		       views, likes, duration, reading_time, reactions,
		       tags, published_at, score, created_at, updated_at
		FROM contents %s
		ORDER BY %s
		LIMIT $%d OFFSET $%d
	`, whereSQL, orderBy, limitIdx, offsetIdx), queryArgs...)
	if err != nil {
		return domain.SearchResult{}, fmt.Errorf("search query: %w", err)
	}
	defer rows.Close()

	var items []domain.Content
	for rows.Next() {
		var c domain.Content
		if err := rows.Scan(
			&c.ID, &c.ExternalID, &c.ProviderID, &c.Title, &c.Type,
			&c.Views, &c.Likes, &c.Duration, &c.ReadingTime, &c.Reactions,
			&c.Tags, &c.PublishedAt, &c.Score, &c.CreatedAt, &c.UpdatedAt,
		); err != nil {
			return domain.SearchResult{}, fmt.Errorf("scan content: %w", err)
		}
		items = append(items, c)
	}
	if err := rows.Err(); err != nil {
		return domain.SearchResult{}, fmt.Errorf("rows error: %w", err)
	}

	return domain.SearchResult{
		Items:      items,
		TotalCount: total,
		Page:       params.Page,
		Limit:      params.Limit,
	}, nil
}

// FindByID returns a single content item by its database ID.
func (r *PostgresContentRepository) FindByID(ctx context.Context, id int64) (*domain.Content, error) {
	var c domain.Content
	err := r.pool.QueryRow(ctx, `
		SELECT id, external_id, provider_id, title, type,
		       views, likes, duration, reading_time, reactions,
		       tags, published_at, score, created_at, updated_at
		FROM contents WHERE id = $1
	`, id).Scan(
		&c.ID, &c.ExternalID, &c.ProviderID, &c.Title, &c.Type,
		&c.Views, &c.Likes, &c.Duration, &c.ReadingTime, &c.Reactions,
		&c.Tags, &c.PublishedAt, &c.Score, &c.CreatedAt, &c.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("find by id %d: %w", id, err)
	}
	return &c, nil
}

// IsEmpty returns true if the contents table has no rows.
func (r *PostgresContentRepository) IsEmpty(ctx context.Context) (bool, error) {
	var count int64
	if err := r.pool.QueryRow(ctx, "SELECT COUNT(*) FROM contents").Scan(&count); err != nil {
		return false, fmt.Errorf("is empty: %w", err)
	}
	return count == 0, nil
}
