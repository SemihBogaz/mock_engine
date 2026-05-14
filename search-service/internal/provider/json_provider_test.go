package provider_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"search-service/internal/domain"
	"search-service/internal/provider"
)

const jsonFixture = `{
  "contents": [
    {
      "id": "v1",
      "title": "Go Programming Tutorial",
      "type": "video",
      "metrics": {
        "views": 15000,
        "likes": 1200,
        "duration": "15:30"
      },
      "published_at": "2024-03-15T10:00:00Z",
      "tags": ["programming", "tutorial"]
    },
    {
      "id": "v2",
      "title": "Docker Basics",
      "type": "video",
      "metrics": {
        "views": 8000,
        "likes": 600,
        "duration": "10:00"
      },
      "published_at": "2024-02-20T09:00:00Z",
      "tags": ["devops"]
    }
  ],
  "pagination": {"total": 2, "page": 1, "per_page": 10}
}`

func TestJSONProvider_Fetch(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(jsonFixture))
	}))
	defer srv.Close()

	p := provider.NewJSONProvider("provider1", srv.URL, srv.Client())
	contents, err := p.Fetch(context.Background())
	if err != nil {
		t.Fatalf("Fetch failed: %v", err)
	}

	if len(contents) != 2 {
		t.Fatalf("expected 2 items, got %d", len(contents))
	}

	c := contents[0]
	if c.ExternalID != "v1" {
		t.Errorf("ExternalID: expected v1, got %s", c.ExternalID)
	}
	if c.Title != "Go Programming Tutorial" {
		t.Errorf("Title: expected 'Go Programming Tutorial', got %s", c.Title)
	}
	if c.Type != domain.ContentTypeVideo {
		t.Errorf("Type: expected video, got %s", c.Type)
	}
	if c.Views != 15000 {
		t.Errorf("Views: expected 15000, got %d", c.Views)
	}
	if c.Likes != 1200 {
		t.Errorf("Likes: expected 1200, got %d", c.Likes)
	}
	if c.Duration != "15:30" {
		t.Errorf("Duration: expected 15:30, got %s", c.Duration)
	}
	if len(c.Tags) != 2 || c.Tags[0] != "programming" {
		t.Errorf("Tags: unexpected %v", c.Tags)
	}
	if c.ProviderID != "provider1" {
		t.Errorf("ProviderID: expected provider1, got %s", c.ProviderID)
	}
}

func TestJSONProvider_Fetch_HTTPError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	p := provider.NewJSONProvider("provider1", srv.URL, srv.Client())
	_, err := p.Fetch(context.Background())
	if err == nil {
		t.Fatal("expected error on 500 response, got nil")
	}
}