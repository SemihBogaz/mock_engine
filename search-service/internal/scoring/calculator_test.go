package scoring_test

import (
	"math"
	"testing"
	"time"

	"search-service/internal/domain"
	"search-service/internal/scoring"
)

func TestCalculate_Video(t *testing.T) {
	calc := scoring.NewCalculator()

	content := domain.Content{
		Type:        domain.ContentTypeVideo,
		Views:       15000,
		Likes:       1200,
		PublishedAt: time.Now().Add(-3 * 24 * time.Hour), // 3 gün önce
	}

	// baseScore  = 15000/1000 + 1200/100 = 15 + 12 = 27
	// coeff      = 1.5
	// recency    = 5 (< 1 hafta)
	// engagement = (1200/15000) * 10 = 0.8
	// final      = 27*1.5 + 5 + 0.8 = 46.3
	expected := 46.3
	got := calc.Calculate(content)

	if math.Abs(got-expected) > 0.01 {
		t.Errorf("video score: expected %.2f, got %.2f", expected, got)
	}
}

func TestCalculate_Article(t *testing.T) {
	calc := scoring.NewCalculator()

	content := domain.Content{
		Type:        domain.ContentTypeArticle,
		ReadingTime: 8,
		Reactions:   450,
		PublishedAt: time.Now().Add(-1 * 24 * time.Hour), // 1 gün önce
	}

	// baseScore  = 8 + 450/50 = 8 + 9 = 17
	// coeff      = 1.0
	// recency    = 5 (< 1 hafta)
	// engagement = (450/8) * 5 = 281.25
	// final      = 17*1.0 + 5 + 281.25 = 303.25
	expected := 303.25
	got := calc.Calculate(content)

	if math.Abs(got-expected) > 0.01 {
		t.Errorf("article score: expected %.2f, got %.2f", expected, got)
	}
}

func TestCalculate_Video_ZeroViews(t *testing.T) {
	calc := scoring.NewCalculator()

	content := domain.Content{
		Type:        domain.ContentTypeVideo,
		Views:       0,
		Likes:       0,
		PublishedAt: time.Now().Add(-200 * 24 * time.Hour), // çok eski, recency=0
	}

	// baseScore  = 0/1000 + 0/100 = 0
	// coeff      = 1.5
	// recency    = 0 (> 3 ay)
	// engagement = 0 (views=0, bölme koruması)
	// final      = 0
	got := calc.Calculate(content)

	if got != 0 {
		t.Errorf("zero views video: expected 0, got %.2f", got)
	}
}

func TestCalculate_Article_ZeroReadingTime(t *testing.T) {
	calc := scoring.NewCalculator()

	content := domain.Content{
		Type:        domain.ContentTypeArticle,
		ReadingTime: 0,
		Reactions:   100,
		PublishedAt: time.Now().Add(-200 * 24 * time.Hour),
	}

	// engagement = 0 (reading_time=0, bölme koruması)
	// final      = (0 + 100/50) * 1.0 + 0 + 0 = 2.0
	expected := 2.0
	got := calc.Calculate(content)

	if math.Abs(got-expected) > 0.01 {
		t.Errorf("zero reading_time: expected %.2f, got %.2f", expected, got)
	}
}

func TestCalculate_RecencyBrackets(t *testing.T) {
	calc := scoring.NewCalculator()

	base := domain.Content{
		Type:  domain.ContentTypeVideo,
		Views: 0,
		Likes: 0,
	}

	cases := []struct {
		age      time.Duration
		expected float64
	}{
		{3 * 24 * time.Hour, 5},
		{15 * 24 * time.Hour, 3},
		{60 * 24 * time.Hour, 1},
		{200 * 24 * time.Hour, 0},
	}

	for _, tc := range cases {
		c := base
		c.PublishedAt = time.Now().Add(-tc.age)
		got := calc.Calculate(c)
		if math.Abs(got-tc.expected) > 0.01 {
			t.Errorf("age %v: expected %.1f, got %.2f", tc.age, tc.expected, got)
		}
	}
}
