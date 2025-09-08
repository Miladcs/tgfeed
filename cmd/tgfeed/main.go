package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/nDmitry/tgfeed/internal/api/rest"
	"github.com/nDmitry/tgfeed/internal/app"
	"github.com/nDmitry/tgfeed/internal/cache"
	"github.com/nDmitry/tgfeed/internal/feed"
	"github.com/redis/go-redis/v9"
)

var appCache cache.Cache

func initCache(logger *slog.Logger) {
	// Check if Redis is explicitly disabled
	if os.Getenv("DISABLE_REDIS") == "true" {
		logger.Info("Redis explicitly disabled, using in-memory cache")
		defaultExp := 5 * time.Minute
		cleanupInt := 10 * time.Minute
		appCache = cache.NewInMemoryCache(defaultExp, cleanupInt)
		return
	}

	redisURL := os.Getenv("REDIS_URL")
	if redisURL == "" {
		redisHost := os.Getenv("REDIS_HOST")
		if redisHost != "" {
			redisURL = fmt.Sprintf("%s:6379", redisHost)
		}
	}

	if redisURL != "" {
		client := redis.NewClient(&redis.Options{
			Addr:     redisURL,
			Password: os.Getenv("REDIS_PASSWORD"),
			DB:       0,
		})

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		if err := client.Ping(ctx).Err(); err != nil {
			logger.Warn("Failed to connect to Redis, falling back to in-memory cache", "url", redisURL, "error", err)
			// Fall through to in-memory cache
		} else {
			appCache = cache.NewRedisCache(client)
			logger.Info("Using Redis cache", "url", redisURL)
			return
		}
	}

	// Fallback to in-memory
	defaultExp := 5 * time.Minute
	cleanupInt := 10 * time.Minute
	appCache = cache.NewInMemoryCache(defaultExp, cleanupInt)
	logger.Info("Using in-memory cache (Redis not configured or unavailable)")
}

func main() {
	logger := app.Logger()
	slog.SetDefault(logger)

	// Create a cancellable context for graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())

	// Setup signal handling for graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	go func() {
		<-sigChan
		logger.Info("Received first shutdown signal, starting graceful shutdown...")
		cancel()

		// If we receive a second signal, exit immediately
		<-sigChan
		logger.Info("Received second shutdown signal, exiting immediately...")
		os.Exit(1)
	}()

	initCache(logger) // Initialize cache (Redis or in-memory)

	port := os.Getenv("HTTP_SERVER_PORT")
	if port == "" {
		port = "8080"
	}

	scraper := feed.NewDefaultScraper()
	generator := &feed.Generator{}

	// Initialize and run the HTTP server with the cache interface
	server := rest.NewServer(appCache, scraper, generator, port)

	if err := server.Run(ctx); err != nil {
		logger.Error("Server error", "error", err)
		os.Exit(1)
	}

	logger.Info("Server exited gracefully")
}