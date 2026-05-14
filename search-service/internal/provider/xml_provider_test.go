package provider_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"search-service/internal/domain"
	"search-service/internal/provider"
)

const xmlFixture = `<?xml version="1.0" encoding="UTF-8"?>
<feed>
  <items>
    <item>
      <id>v1</id>
      <headline>Introduction to Docker</headline>
      <type>video</type>
      <stats>
        <views>22000</views>
        <likes>1800</likes>
        <duration>25:15</duration>
      </stats>
      <publication_date>2024-03-15</publication_date>
      <categories><category>devops</category></categories>
    </item>
    <item>
      <id>a1</id>
      <headline>Clean Architecture in Go</headline>
      <type>article</type>
      <stats>
        <reading_time>8</reading_time>
        <reactions>450</reactions>
        <comments>25</comments>
      </stats>
      <publication_date>2024-03-14</publication_date>
      <categories><category>programming</category></categories>
    </item>
  </items>
  <meta>
    <total_count>2</total_count>
    <current_page>1</current_page>
    <items_per_page>10</items_per_page>
  </meta>
</feed>`

func TestXMLProvider_Fetch(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/xml")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(xmlFixture))
	}))
	defer srv.Close()

	p := provider.NewXMLProvider("provider2", srv.URL, srv.Client())
	contents, err := p.Fetch(context.Background())
	if err != nil {
		t.Fatalf("Fetch failed: %v", err)
	}

	if len(contents) != 2 {
		t.Fatalf("expected 2 items, got %d", len(contents))
	}

	video := contents[0]
	if video.ExternalID != "v1" {
		t.Errorf("ExternalID: expected v1, got %s", video.ExternalID)
	}
	if video.Title != "Introduction to Docker" {
		t.Errorf("Title: expected 'Introduction to Docker', got %s", video.Title)
	}
	if video.Type != domain.ContentTypeVideo {
		t.Errorf("Type: expected video, got %s", video.Type)
	}
	if video.Views != 22000 {
		t.Errorf("Views: expected 22000, got %d", video.Views)
	}
	if video.Duration != "25:15" {
		t.Errorf("Duration: expected 25:15, got %s", video.Duration)
	}
	if len(video.Tags) != 1 || video.Tags[0] != "devops" {
		t.Errorf("Tags: unexpected %v", video.Tags)
	}
	if video.ProviderID != "provider2" {
		t.Errorf("ProviderID: expected provider2, got %s", video.ProviderID)
	}

	article := contents[1]
	if article.ExternalID != "a1" {
		t.Errorf("ExternalID: expected a1, got %s", article.ExternalID)
	}
	if article.Type != domain.ContentTypeArticle {
		t.Errorf("Type: expected article, got %s", article.Type)
	}
	if article.ReadingTime != 8 {
		t.Errorf("ReadingTime: expected 8, got %d", article.ReadingTime)
	}
	if article.Reactions != 450 {
		t.Errorf("Reactions: expected 450, got %d", article.Reactions)
	}
}

func TestXMLProvider_Fetch_HTTPError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer srv.Close()

	p := provider.NewXMLProvider("provider2", srv.URL, srv.Client())
	_, err := p.Fetch(context.Background())
	if err == nil {
		t.Fatal("expected error on 503 response, got nil")
	}
}