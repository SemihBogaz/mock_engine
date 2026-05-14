package provider

import (
	"fmt"
	"net/http"
	"time"

	"search-service/internal/domain"
)

// NewProvider returns a ContentProvider for the given domain.Provider based on its format.
func NewProvider(p domain.Provider) (ContentProvider, error) {
	client := &http.Client{Timeout: 10 * time.Second}
	switch p.Format {
	case "json":
		return NewJSONProvider(p.Name, p.URL, client), nil
	case "xml":
		return NewXMLProvider(p.Name, p.URL, client), nil
	default:
		return nil, fmt.Errorf("unknown provider format: %s", p.Format)
	}
}