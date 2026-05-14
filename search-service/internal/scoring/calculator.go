package scoring

import (
	"time"

	"search-service/internal/domain"
)

// Calculator computes a final score for a content item using the canonical formula:
// Final = (baseScore * typeCoefficient) + recencyScore + engagementScore
type Calculator struct{}

// NewCalculator creates a new Calculator.
func NewCalculator() *Calculator {
	return &Calculator{}
}

// Calculate returns the final score for the given content item.
func (c *Calculator) Calculate(content domain.Content) float64 {
	base := c.baseScore(content)
	coeff := c.typeCoefficient(content.Type)
	recency := c.recencyScore(content.PublishedAt)
	engagement := c.engagementScore(content)
	return base*coeff + recency + engagement
}

// baseScore computes the raw base score depending on content type.
func (c *Calculator) baseScore(content domain.Content) float64 {
	switch content.Type {
	case domain.ContentTypeVideo:
		return float64(content.Views)/1000 + float64(content.Likes)/100
	case domain.ContentTypeArticle:
		return float64(content.ReadingTime) + float64(content.Reactions)/50
	default:
		return 0
	}
}

// typeCoefficient returns the multiplier for the given content type.
func (c *Calculator) typeCoefficient(t domain.ContentType) float64 {
	switch t {
	case domain.ContentTypeVideo:
		return 1.5
	case domain.ContentTypeArticle:
		return 1.0
	default:
		return 1.0
	}
}

// recencyScore returns an additive bonus based on how recently the content was published.
func (c *Calculator) recencyScore(publishedAt time.Time) float64 {
	age := time.Since(publishedAt)
	switch {
	case age < 7*24*time.Hour:
		return 5
	case age < 30*24*time.Hour:
		return 3
	case age < 90*24*time.Hour:
		return 1
	default:
		return 0
	}
}

// engagementScore computes the engagement bonus, guarded against division by zero.
func (c *Calculator) engagementScore(content domain.Content) float64 {
	switch content.Type {
	case domain.ContentTypeVideo:
		if content.Views == 0 {
			return 0
		}
		return (float64(content.Likes) / float64(content.Views)) * 10
	case domain.ContentTypeArticle:
		if content.ReadingTime == 0 {
			return 0
		}
		return (float64(content.Reactions) / float64(content.ReadingTime)) * 5
	default:
		return 0
	}
}
