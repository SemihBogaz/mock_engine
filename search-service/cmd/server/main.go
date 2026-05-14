package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"search-service/internal/cache"
	"search-service/internal/handler"
	"search-service/internal/repository"
	"search-service/internal/scoring"
	syncsvc "search-service/internal/sync"
	"search-service/pkg/migrate"
)

func main() {
	dbURL := mustEnv("DB_URL")
	redisAddr := mustEnv("REDIS_URL")
	addr := envOr("ADDR", ":8080")
	migrationsPath := envOr("MIGRATIONS_PATH", "./migrations")

	// --- DB ---
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		log.Fatalf("connect db: %v", err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("ping db: %v", err)
	}

	// --- Migrations ---
	if err := migrate.Run(dbURL, migrationsPath); err != nil {
		log.Fatalf("migrate: %v", err)
	}
	log.Println("migrations applied")

	// --- Redis ---
	redisClient := redis.NewClient(&redis.Options{Addr: redisAddr})
	defer redisClient.Close()

	if err := redisClient.Ping(ctx).Err(); err != nil {
		log.Fatalf("ping redis: %v", err)
	}

	// --- Dependencies ---
	redisCache := cache.NewRedisCache(redisAddr)
	contentRepo := repository.NewPostgresContentRepository(pool)
	providerRepo := repository.NewPostgresProviderRepository(pool)
	calculator := scoring.NewCalculator()
	syncService := syncsvc.NewSyncService(providerRepo, contentRepo, redisCache, calculator)

	// --- Handlers ---
	searchHandler := handler.NewSearchHandler(contentRepo, redisCache, syncService)
	syncHandler := handler.NewSyncHandler(syncService)
	healthHandler := handler.NewHealthHandler(pool, redisClient)

	router := handler.NewRouter(searchHandler, syncHandler, healthHandler)

	// --- Server ---
	srv := &http.Server{
		Addr:         addr,
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// --- Graceful Shutdown ---
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		log.Printf("server listening on %s", addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %v", err)
		}
	}()

	<-quit
	log.Println("shutting down...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("server shutdown: %v", err)
	}

	log.Println("server stopped")
}

func mustEnv(key string) string {
	v := os.Getenv(key)
	if v == "" {
		log.Fatalf("required env variable %s is not set", key)
	}
	return v
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}