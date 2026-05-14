package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

// NewRouter sets up and returns the Chi router with all routes.
func NewRouter(
	searchHandler *SearchHandler,
	syncHandler *SyncHandler,
	healthHandler *HealthHandler,
) http.Handler {
	r := chi.NewRouter()

	r.Use(RecoverMiddleware)
	r.Use(LoggingMiddleware)
	r.Use(JSONMiddleware)

	r.Get("/health", healthHandler.HandleHealth)

	r.Route("/api/v1", func(r chi.Router) {
		r.Get("/search", searchHandler.HandleSearch)
		r.Post("/sync", syncHandler.HandleSync)
	})

	return r
}