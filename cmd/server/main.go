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

	"isiintegrationday/internal/config"
	"isiintegrationday/internal/database"
	"isiintegrationday/internal/handler"
	"isiintegrationday/internal/realtime"
	"isiintegrationday/internal/repository"
	"isiintegrationday/internal/storage"
)

func main() {
	cfg := config.Load()
	if err := cfg.Validate(); err != nil {
		log.Fatalf("invalid configuration: %v", err)
	}

	db, err := database.Open(cfg)
	if err != nil {
		log.Fatalf("failed to initialize PostgreSQL database: %v", err)
	}
	defer db.Close()

	objects, err := initObjectStore(cfg)
	if err != nil {
		log.Fatalf("failed to initialize object storage (%s): %v", cfg.StorageDriver, err)
	}

	store := repository.NewStore(db, cfg.QRSecret)
	hub := realtime.NewHub()
	api := handler.NewAPI(cfg, store, objects, hub)

	stopCleanup := make(chan struct{})
	go runSessionCleanup(store, stopCleanup)

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           api.Routes(),
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	go func() {
		log.Printf("ISI Integration Day API listening on :%s (storage=%s)", cfg.Port, cfg.StorageDriver)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server error: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	close(stopCleanup)
	log.Println("Shutting down server...")
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("forced shutdown: %v", err)
	}
}

func initObjectStore(cfg config.Config) (storage.ObjectStore, error) {
	if cfg.StorageDriver == "s3" {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		return storage.NewS3Store(ctx, storage.S3Config{
			Endpoint:     cfg.S3Endpoint,
			Region:       cfg.S3Region,
			Bucket:       cfg.S3Bucket,
			AccessKey:    cfg.S3AccessKey,
			SecretKey:    cfg.S3SecretKey,
			UsePathStyle: cfg.S3UsePathStyle,
		})
	}
	return storage.NewLocalStore(cfg.UploadDir)
}

func runSessionCleanup(store *repository.Store, stop <-chan struct{}) {
	ticker := time.NewTicker(time.Hour)
	defer ticker.Stop()
	for {
		select {
		case <-stop:
			return
		case <-ticker.C:
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			_ = store.PurgeExpiredSessions(ctx)
			cancel()
		}
	}
}
