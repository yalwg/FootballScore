package app

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"footballscore/internal/auth"
	"footballscore/internal/config"
	"footballscore/internal/db"
	"footballscore/internal/httpapi"
	"footballscore/internal/service"
	"footballscore/internal/storage"
	"footballscore/internal/store"
)

func NewServer() (*http.Server, func(), error) {
	cfg := config.Load()

	conn, err := db.OpenPostgres(cfg.DatabaseURL)
	if err != nil {
		return nil, nil, fmt.Errorf("connect database: %w", err)
	}
	if err := db.RunMigrations(context.Background(), conn); err != nil {
		if sqlDB, dbErr := conn.DB(); dbErr == nil {
			_ = sqlDB.Close()
		}
		return nil, nil, fmt.Errorf("run migrations: %w", err)
	}
	if err := db.SeedDefaults(context.Background(), conn); err != nil {
		if sqlDB, dbErr := conn.DB(); dbErr == nil {
			_ = sqlDB.Close()
		}
		return nil, nil, fmt.Errorf("seed defaults: %w", err)
	}

	fileStorage, err := storage.NewLocalStorage(cfg.UploadDir, "/uploads")
	if err != nil {
		if sqlDB, dbErr := conn.DB(); dbErr == nil {
			_ = sqlDB.Close()
		}
		return nil, nil, fmt.Errorf("init storage: %w", err)
	}

	authSvc := auth.NewService(cfg.JWTSecret)
	repo := store.NewPostgresStore(conn)
	svc := service.NewFootballService(repo, authSvc)
	handler := httpapi.NewHandler(svc, fileStorage)
	router := httpapi.NewRouter(httpapi.RouterDeps{
		Handler: handler,
		Auth:    authSvc,
		Uploads: fileStorage.Handler(),
	})

	server := &http.Server{
		Addr:         cfg.HTTPAddr,
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	cleanup := func() {
		if sqlDB, err := conn.DB(); err == nil {
			_ = sqlDB.Close()
		}
	}

	return server, cleanup, nil
}
