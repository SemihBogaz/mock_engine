package domain

// SearchParams holds the validated parameters for a content search query.
type SearchParams struct {
	Query   string      `json:"q"`
	Type    ContentType `json:"type"`
	Sort    string      `json:"sort"`
	Page    int         `json:"page"`
	Limit   int         `json:"limit"`
}

// SearchResult holds a paginated list of content items with metadata.
type SearchResult struct {
	Items      []Content `json:"items"`
	TotalCount int64     `json:"total_count"`
	Page       int       `json:"page"`
	Limit      int       `json:"limit"`
}
