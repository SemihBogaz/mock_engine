package domain

import "time"

// ContentType represents the type of content returned by providers.
type ContentType string

const (
	ContentTypeVideo   ContentType = "video"
	ContentTypeArticle ContentType = "article"
)

// Content represents a normalized content item from any provider.
type Content struct {
	ID          int64       `json:"id"           db:"id"`
	ProviderID  string      `json:"provider_id"  db:"provider_id"`
	ExternalID  string      `json:"external_id"  db:"external_id"`
	Title       string      `json:"title"        db:"title"`
	Type        ContentType `json:"type"         db:"type"`
	Score       float64     `json:"score"        db:"score"`
	Views       int64       `json:"views"        db:"views"`
	Likes       int64       `json:"likes"        db:"likes"`
	Duration    int         `json:"duration"     db:"duration"`
	ReadingTime int         `json:"reading_time" db:"reading_time"`
	Reactions   int64       `json:"reactions"    db:"reactions"`
	Tags        []string    `json:"tags"         db:"tags"`
	PublishedAt time.Time   `json:"published_at" db:"published_at"`
	CreatedAt   time.Time   `json:"created_at"   db:"created_at"`
	UpdatedAt   time.Time   `json:"updated_at"   db:"updated_at"`
}
