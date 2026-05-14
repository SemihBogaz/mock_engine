package provider

import (
	"context"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"time"

	"search-service/internal/domain"
)

type xmlStats struct {
	Views       int64  `xml:"views"`
	Likes       int64  `xml:"likes"`
	Duration    string `xml:"duration"`
	ReadingTime int    `xml:"reading_time"`
	Reactions   int64  `xml:"reactions"`
	Comments    int64  `xml:"comments"`
}

type xmlCategories struct {
	Categories []string `xml:"category"`
}

type xmlItem struct {
	ID              string        `xml:"id"`
	Headline        string        `xml:"headline"`
	Type            string        `xml:"type"`
	Stats           xmlStats      `xml:"stats"`
	PublicationDate string        `xml:"publication_date"`
	Categories      xmlCategories `xml:"categories"`
}

type xmlFeed struct {
	Items []xmlItem `xml:"items>item"`
}

// XMLProvider fetches content from an XML-format provider (Provider 2).
type XMLProvider struct {
	name   string
	url    string
	client *http.Client
}

// NewXMLProvider creates a new XMLProvider.
func NewXMLProvider(name, url string, client *http.Client) *XMLProvider {
	return &XMLProvider{name: name, url: url, client: client}
}

// Name returns the provider identifier.
func (p *XMLProvider) Name() string { return p.name }

// Fetch retrieves content items from the XML endpoint.
func (p *XMLProvider) Fetch(ctx context.Context) ([]domain.Content, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, p.url, nil)
	if err != nil {
		return nil, fmt.Errorf("xml provider %s: new request: %w", p.name, err)
	}

	resp, err := p.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("xml provider %s: do request: %w", p.name, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("xml provider %s: unexpected status %d", p.name, resp.StatusCode)
	}

	var feed xmlFeed
	if err := xml.NewDecoder(io.LimitReader(resp.Body, 10<<20)).Decode(&feed); err != nil {
		return nil, fmt.Errorf("xml provider %s: decode: %w", p.name, err)
	}

	contents := make([]domain.Content, 0, len(feed.Items))
	for _, item := range feed.Items {
		publishedAt, err := time.Parse("2006-01-02", item.PublicationDate)
		if err != nil {
			return nil, fmt.Errorf("xml provider %s: parse publication_date %q: %w", p.name, item.PublicationDate, err)
		}

		contents = append(contents, domain.Content{
			ProviderID:  p.name,
			ExternalID:  item.ID,
			Title:       item.Headline,
			Type:        domain.ContentType(item.Type),
			Views:       item.Stats.Views,
			Likes:       item.Stats.Likes,
			Duration:    item.Stats.Duration,
			ReadingTime: item.Stats.ReadingTime,
			Reactions:   item.Stats.Reactions,
			Tags:        item.Categories.Categories,
			PublishedAt: publishedAt,
		})
	}
	return contents, nil
}