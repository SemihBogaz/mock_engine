package provider_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"search-service/internal/domain"
	"search-service/internal/provider"
)

func TestNewProvider_JSON(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"contents":[]}`))
	}))
	defer srv.Close()

	p := domain.Provider{Name: "provider1", URL: srv.URL, Format: "json"}
	adapter, err := provider.NewProvider(p)
	if err != nil {
		t.Fatalf("NewProvider json: %v", err)
	}
	if adapter.Name() != "provider1" {
		t.Errorf("Name: expected provider1, got %s", adapter.Name())
	}
	if _, err := adapter.Fetch(context.Background()); err != nil {
		t.Errorf("Fetch: %v", err)
	}
}

func TestNewProvider_XML(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/xml")
		_, _ = w.Write([]byte(`<feed><items></items></feed>`))
	}))
	defer srv.Close()

	p := domain.Provider{Name: "provider2", URL: srv.URL, Format: "xml"}
	adapter, err := provider.NewProvider(p)
	if err != nil {
		t.Fatalf("NewProvider xml: %v", err)
	}
	if adapter.Name() != "provider2" {
		t.Errorf("Name: expected provider2, got %s", adapter.Name())
	}
	if _, err := adapter.Fetch(context.Background()); err != nil {
		t.Errorf("Fetch: %v", err)
	}
}

func TestNewProvider_UnknownFormat(t *testing.T) {
	p := domain.Provider{Name: "unknown", URL: "http://example.com", Format: "csv"}
	_, err := provider.NewProvider(p)
	if err == nil {
		t.Fatal("expected error for unknown format, got nil")
	}
}

func TestJSONProvider_Name(t *testing.T) {
	p := provider.NewJSONProvider("myprovider", "http://example.com", http.DefaultClient)
	if p.Name() != "myprovider" {
		t.Errorf("expected myprovider, got %s", p.Name())
	}
}

func TestXMLProvider_Name(t *testing.T) {
	p := provider.NewXMLProvider("myprovider", "http://example.com", http.DefaultClient)
	if p.Name() != "myprovider" {
		t.Errorf("expected myprovider, got %s", p.Name())
	}
}

func TestJSONProvider_InvalidJSON(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`not json`))
	}))
	defer srv.Close()

	p := provider.NewJSONProvider("p1", srv.URL, srv.Client())
	_, err := p.Fetch(context.Background())
	if err == nil {
		t.Fatal("expected error on invalid JSON, got nil")
	}
}

func TestXMLProvider_InvalidXML(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`not xml`))
	}))
	defer srv.Close()

	p := provider.NewXMLProvider("p2", srv.URL, srv.Client())
	_, err := p.Fetch(context.Background())
	if err == nil {
		t.Fatal("expected error on invalid XML, got nil")
	}
}