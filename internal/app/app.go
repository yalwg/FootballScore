package app

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"footballscore/internal/config"
	"footballscore/internal/db"
	"footballscore/internal/httpapi"
	"footballscore/internal/service"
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

	repo := store.NewPostgresStore(conn)
	svc := service.NewFootballService(repo)
	handler := httpapi.NewHandler(svc)
	router := httpapi.NewRouter(handler)

	server := &http.Server{
		Addr:         cfg.HTTPAddr,
		Handler:      router,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  30 * time.Second,
	}

	cleanup := func() {
		if sqlDB, err := conn.DB(); err == nil {
			_ = sqlDB.Close()
		}
	}

	return server, cleanup, nil
}
