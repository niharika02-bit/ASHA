package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/project-asha/api/internal/api"
	"github.com/project-asha/api/internal/config"
	"github.com/project-asha/api/internal/repository"
	"github.com/project-asha/api/internal/service"
)

func main() {
	cfg := config.Load()
	ctx := context.Background()

	store := openStore(ctx, cfg)
	defer store.Close()

	media, err := service.NewMediaStore(cfg.MediaDir, cfg.MaxUploadBytes)
	if err != nil {
		log.Fatalf("initialize private media storage: %v", err)
	}

	ai := service.NewAIClient(cfg.AIServiceURL, cfg.RequestTimeout)
	app := service.NewApp(store, ai)
	server := api.Server{Config: cfg, Store: store, App: app, AI: ai, Media: media}
	httpServer := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           server.Router(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      20 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		log.Printf("Asha API v0.4.0 listening on :%s (storage=%s, media=%s)", cfg.Port, store.Mode(), cfg.MediaDir)
		if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("Asha API server: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop
	log.Println("Asha API shutting down")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		log.Printf("graceful shutdown: %v", err)
	}
}

func openStore(ctx context.Context, cfg config.Config) repository.Store {
	if cfg.UseMemoryStore || cfg.DatabaseURL == "" {
		log.Println("Asha API storage: seeded in-memory mode")
		return repository.NewMemoryStore()
	}

	pg, err := repository.NewPostgresStore(ctx, cfg.DatabaseURL)
	if err == nil {
		log.Println("Asha API storage: PostgreSQL")
		return pg
	}
	if !cfg.AllowMemoryFallback {
		log.Fatalf("PostgreSQL is required but unavailable: %v", err)
	}
	log.Printf("PostgreSQL unavailable (%v); falling back to seeded in-memory mode", err)
	return repository.NewMemoryStore()
}
