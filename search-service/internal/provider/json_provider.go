package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"search-service/internal/domain"
)

type jsonMetrics struct {
	Views    int64  `json:"views"`
	Likes    int64  `json:"likes"`
	Duration string `json:"duration"`
}

type jsonItem struct {
	ID          string      `json:"id"`
	Title       string      `json:"title"`
	Type        string      `json:"type"`
	Metrics     jsonMetrics `json:"metrics"`
	PublishedAt string      `json:"published_at"`
	Tags        []string    `json:"tags"`
}

type jsonResponse struct {
	Contents []jsonItem `json:"contents"`
}

// JSONProvider fetches content from a JSON-format provider (Provider 1).
type JSONProvider struct {
	name   string
	url    string
	client *http.Client
}

// NewJSONProvider creates a new JSONProvider.
func NewJSONProvider(name, url string, client *http.Client) *JSONProvider {
	return &JSONProvider{name: name, url: url, client: client}
}

// Name returns the provider identifier.
func (p *JSONProvider) Name() string { return p.name }

// Fetch retrieves content items from the JSON endpoint.
func (p *JSONProvider) Fetch(ctx context.Context) ([]domain.Content, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, p.url, nil)
	if err != nil {
		return nil, fmt.Errorf("json provider %s: new request: %w", p.name, err)
	}

	resp, err := p.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("json provider %s: do request: %w", p.name, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("json provider %s: unexpected status %d", p.name, resp.StatusCode)
	}

	var payload jsonResponse
	if err := json.NewDecoder(io.LimitReader(resp.Body, 10<<20)).Decode(&payload); err != nil {
		return nil, fmt.Errorf("json provider %s: decode: %w", p.name, err)
	}

	contents := make([]domain.Content, 0, len(payload.Contents))
	for _, item := range payload.Contents {
		publishedAt, err := time.Parse(time.RFC3339, item.PublishedAt)
		if err != nil {
			return nil, fmt.Errorf("json provider %s: parse published_at %q: %w", p.name, item.PublishedAt, err)
		}

		contents = append(contents, domain.Content{
			ProviderID:  p.name,
			ExternalID:  item.ID,
			Title:       item.Title,
			Type:        domain.ContentType(item.Type),
			Views:       item.Metrics.Views,
			Likes:       item.Metrics.Likes,
			Duration:    item.Metrics.Duration,
			PublishedAt: publishedAt,
			Tags:        item.Tags,
		})
	}
	return contents, nil
}