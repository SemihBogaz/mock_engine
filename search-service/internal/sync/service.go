package sync

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	gosync "sync"

	"search-service/internal/cache"
	"search-service/internal/domain"
	"search-service/internal/provider"
	"search-service/internal/repository"
	"search-service/internal/scoring"
)

// SyncResult holds the outcome of a sync operation for all providers.
type SyncResult struct {
	Results []ProviderResult
}

// ProviderResult holds the outcome of a single provider's fetch-and-store.
type ProviderResult struct {
	ProviderName string
	Count        int
	Err          error
}

// SyncService orchestrates fetching content from providers and storing it.
type SyncService struct {
	providerRepo repository.ProviderRepository
	contentRepo  repository.ContentRepository
	cache        cache.Cache
	calculator   *scoring.Calculator
}

// NewSyncService creates a new SyncService.
func NewSyncService(
	providerRepo repository.ProviderRepository,
	contentRepo repository.ContentRepository,
	c cache.Cache,
	calculator *scoring.Calculator,
) *SyncService {
	return &SyncService{
		providerRepo: providerRepo,
		contentRepo:  contentRepo,
		cache:        c,
		calculator:   calculator,
	}
}

// GetProviders returns active providers, using cache when available.
func (s *SyncService) GetProviders(ctx context.Context) ([]domain.Provider, error) {
	const cacheKey = "providers:active"

	cached, err := s.cache.Get(ctx, cacheKey)
	if err == nil {
		var providers []domain.Provider
		if jsonErr := json.Unmarshal([]byte(cached), &providers); jsonErr == nil {
			return providers, nil
		}
	}

	providers, err := s.providerRepo.GetActive(ctx)
	if err != nil {
		return nil, fmt.Errorf("get active providers: %w", err)
	}

	if data, jsonErr := json.Marshal(providers); jsonErr == nil {
		if setErr := s.cache.Set(ctx, cacheKey, string(data), cache.DefaultTTL); setErr != nil {
			log.Printf("warn: cache set providers: %v", setErr)
		}
	}

	return providers, nil
}

type providerResult struct {
	name     string
	contents []domain.Content
	err      error
}

// FetchAndStore fetches content from all active providers concurrently,
// applies scoring, upserts to DB, and clears the search cache.
func (s *SyncService) FetchAndStore(ctx context.Context) (SyncResult, error) {
	providers, err := s.GetProviders(ctx)
	if err != nil {
		return SyncResult{}, fmt.Errorf("fetch and store: %w", err)
	}

	results := make(chan providerResult, len(providers))
	var wg gosync.WaitGroup

	for _, p := range providers {
		wg.Add(1)
		go func(p domain.Provider) {
			defer wg.Done()
			adapter, adapterErr := provider.NewProvider(p)
			if adapterErr != nil {
				results <- providerResult{name: p.Name, err: adapterErr}
				return
			}

			contents, fetchErr := adapter.Fetch(ctx)
			if fetchErr != nil {
				results <- providerResult{name: p.Name, err: fetchErr}
				return
			}

			for i := range contents {
				contents[i].Score = s.calculator.Calculate(contents[i])
			}

			if upsertErr := s.contentRepo.Upsert(ctx, contents); upsertErr != nil {
				results <- providerResult{name: p.Name, err: upsertErr}
				return
			}

			results <- providerResult{name: p.Name, contents: contents}
		}(p)
	}

	wg.Wait()
	close(results)

	if cacheErr := s.cache.DeleteByPattern(ctx, "search:*"); cacheErr != nil {
		log.Printf("warn: cache delete pattern search:*: %v", cacheErr)
	}

	var syncResult SyncResult
	for r := range results {
		syncResult.Results = append(syncResult.Results, ProviderResult{
			ProviderName: r.name,
			Count:        len(r.contents),
			Err:          r.err,
		})
	}

	return syncResult, nil
}