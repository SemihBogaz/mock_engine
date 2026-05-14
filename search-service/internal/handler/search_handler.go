package handler

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/redis/go-redis/v9"

	"search-service/internal/cache"
	"search-service/internal/domain"
	"search-service/internal/repository"
	"search-service/internal/sync"
)

// Syncer abstracts the sync service for testability.
type Syncer interface {
	FetchAndStore(ctx context.Context) (sync.SyncResult, error)
}

// SearchHandler handles content search requests.
type SearchHandler struct {
	contentRepo repository.ContentRepository
	cache       cache.Cache
	syncService Syncer
}

// NewSearchHandler creates a new SearchHandler.
func NewSearchHandler(
	contentRepo repository.ContentRepository,
	c cache.Cache,
	syncService Syncer,
) *SearchHandler {
	return &SearchHandler{
		contentRepo: contentRepo,
		cache:       c,
		syncService: syncService,
	}
}

// HandleSearch processes search queries with cache → DB → sync fallback.
func (h *SearchHandler) HandleSearch(w http.ResponseWriter, r *http.Request) {
	params, err := parseSearchParams(r)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	cacheKey := buildCacheKey(params)

	// 1. Cache hit?
	if cached, err := h.cache.Get(r.Context(), cacheKey); err == nil {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(cached))
		return
	}

	// 2. Cache miss → DB arama
	result, err := h.contentRepo.Search(r.Context(), params)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	// 3. DB boşsa → sync → tekrar ara
	if result.TotalCount == 0 {
		empty, emptyErr := h.contentRepo.IsEmpty(r.Context())
		if emptyErr != nil {
			w.WriteHeader(http.StatusInternalServerError)
			_ = json.NewEncoder(w).Encode(map[string]string{"error": emptyErr.Error()})
			return
		}
		if empty {
			if _, syncErr := h.syncService.FetchAndStore(r.Context()); syncErr != nil {
				w.WriteHeader(http.StatusInternalServerError)
				_ = json.NewEncoder(w).Encode(map[string]string{"error": syncErr.Error()})
				return
			}
			result, err = h.contentRepo.Search(r.Context(), params)
			if err != nil {
				w.WriteHeader(http.StatusInternalServerError)
				_ = json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
				return
			}
		}
	}

	// 4. Sonucu encode et, cache'e yaz
	data, err := json.Marshal(result)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	_ = h.cache.Set(r.Context(), cacheKey, string(data), cache.DefaultTTL)

	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}

func parseSearchParams(r *http.Request) (domain.SearchParams, error) {
	q := r.URL.Query().Get("q")
	if q == "" {
		return domain.SearchParams{}, errors.New("q parameter is required")
	}

	contentType := domain.ContentType(r.URL.Query().Get("type"))
	if contentType != "" && contentType != domain.ContentTypeVideo && contentType != domain.ContentTypeArticle {
		return domain.SearchParams{}, fmt.Errorf("type must be 'video' or 'article'")
	}

	sort := r.URL.Query().Get("sort")
	if sort == "" {
		sort = "score"
	}
	if sort != "score" && sort != "relevance" {
		return domain.SearchParams{}, fmt.Errorf("sort must be 'score' or 'relevance'")
	}

	page := 1
	if p := r.URL.Query().Get("page"); p != "" {
		v, err := strconv.Atoi(p)
		if err != nil || v < 1 {
			return domain.SearchParams{}, errors.New("page must be a positive integer")
		}
		page = v
	}

	limit := 20
	if l := r.URL.Query().Get("limit"); l != "" {
		v, err := strconv.Atoi(l)
		if err != nil || v < 1 {
			return domain.SearchParams{}, errors.New("limit must be a positive integer")
		}
		if v > 100 {
			return domain.SearchParams{}, errors.New("limit cannot exceed 100")
		}
		limit = v
	}

	return domain.SearchParams{
		Query: q,
		Type:  contentType,
		Sort:  sort,
		Page:  page,
		Limit: limit,
	}, nil
}

func buildCacheKey(p domain.SearchParams) string {
	return fmt.Sprintf("search:%s:%s:%s:%d:%d", p.Query, string(p.Type), p.Sort, p.Page, p.Limit)
}

// isRedisNil checks whether the error is a Redis cache miss.
func isRedisNil(err error) bool {
	return errors.Is(err, redis.Nil)
}