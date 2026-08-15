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

	"github.com/gin-gonic/gin"

	"github.com/bringitback/backend/internal/auth"
	"github.com/bringitback/backend/internal/config"
	"github.com/bringitback/backend/internal/database"
	"github.com/bringitback/backend/internal/middleware"
	"github.com/bringitback/backend/internal/notifications"
	"github.com/bringitback/backend/internal/routes"
	"github.com/bringitback/backend/internal/tags"
)

func main() {
	cfg := config.Load()

	if cfg.IsProduction() {
		gin.SetMode(gin.ReleaseMode)
	}

	db, err := database.Connect(cfg.DatabaseURL, cfg.IsProduction())
	if err != nil {
		log.Fatalf("database connection failed: %v", err)
	}

	if err := database.AutoMigrate(db); err != nil {
		log.Fatalf("database migration failed: %v", err)
	}

	// Wire up services and handlers. Everything is constructed here and
	// passed down explicitly — no globals, no service locator — so the
	// dependency graph is visible in one place.
	tokenIssuer := auth.NewTokenIssuer(cfg.JWTSecret, cfg.JWTExpiry)
	cookieSettings := auth.CookieSettings{Secure: cfg.CookieSecure, Domain: cfg.CookieDomain}

	authService := auth.NewService(db)
	authHandler := auth.NewHandler(authService, tokenIssuer, cookieSettings)

	notificationsService := notifications.NewService(db)
	tagsService := tags.NewService(db, notificationsService)
	tagsHandler := tags.NewHandler(tagsService)

	// Public endpoints (tag lookups, scans, contact/found-report, login,
	// signup) get 5 requests/sec per IP with a burst of 15 — generous for
	// a real finder tapping through a page, tight enough to blunt scripted
	// abuse. Tune via config if this ever needs to vary by environment.
	publicLimiter := middleware.NewRateLimiter(5, 15)

	router := routes.New(routes.Dependencies{
		AuthHandler:    authHandler,
		TagsHandler:    tagsHandler,
		TokenVerifier:  tokenIssuer,
		AllowedOrigins: cfg.AllowedOrigins,
		PublicLimiter:  publicLimiter,
	})

	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      router,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log.Printf("BringItBack API listening on :%s (%s)", cfg.Port, cfg.Env)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server error: %v", err)
		}
	}()

	// Graceful shutdown: stop accepting new connections and give
	// in-flight requests a few seconds to finish before exiting.
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("shutting down...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("forced shutdown: %v", err)
	}
	log.Println("shutdown complete")
}
