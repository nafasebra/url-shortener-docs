// Command api is the composition root for the URL shortener HTTP server.
// It loads configuration, wires dependencies, and manages the server lifecycle.
package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"url-shortener/internal/auth"
	"url-shortener/internal/config"
	"url-shortener/internal/httpapi"
	"url-shortener/internal/observability"
	"url-shortener/internal/ratelimit"
	"url-shortener/internal/session"
	"url-shortener/internal/urls"
	"url-shortener/internal/web"
)

// main starts the API server and blocks until a shutdown signal is received.
func main() {
	logger := observability.NewLogger()

	cfg, err := config.Load()
	if err != nil {
		logger.Error("load config", "error", err)
		return
	}

	// Bound startup dependency checks so the process fails fast when a
	// required service is unavailable.
	startupCtx, cancelStartup := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancelStartup()

	pool, err := cfg.NewPostgresPool(startupCtx)
	if err != nil {
		logger.Error("connect postgres", "error", err)
		return
	}
	defer pool.Close()

	redisClient := cfg.NewRedisClient()
	defer func() { _ = redisClient.Close() }()

	if err := redisClient.Ping(startupCtx).Err(); err != nil {
		logger.Error("connect redis", "error", err)
		return
	}

	sessions := session.NewManager(session.NewRedisStore(redisClient), cfg.SessionTTL)
	limiter := ratelimit.NewLimiter(redisClient)

	authRepo := auth.NewPostgresRepository(pool)
	authService := auth.NewService(authRepo, sessions, cfg.BcryptCost, limiter)
	authHandler := auth.NewHandlerWithConfig(authService, cfg.SessionTTL, cfg.CookieSecure)

	urlRepo := urls.NewPostgresRepository(pool)
	urlService := urls.NewServiceWithConfig(urlRepo, limiter, cfg.BaseURL, cfg.MaxURLLength)
	urlHandler := urls.NewHandler(urlService)

	webHandler, err := web.New("templates", authService, urlService, sessions, cfg.SessionTTL, cfg.CookieSecure, logger)
	if err != nil {
		logger.Error("load templates", "error", err)
		return
	}

	// Build the router. URL creation, listing, and deletion require a valid
	// session; redirects and health checks remain public.
	mux := http.NewServeMux()
	authHandler.RegisterRoutes(mux)
	urlHandler.RegisterRoutesWithAuth(mux, httpapi.RequireAuth(sessions))
	webHandler.RegisterRoutes(mux)

	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	health := observability.NewHealth(pool, redisClient, 2*time.Second)
	mux.HandleFunc("GET /health/live", health.Live)
	mux.HandleFunc("GET /health/ready", health.Ready)

	// Apply cross-cutting middleware from outermost to innermost.
	handler := observability.RequestID(
		observability.AccessLog(logger)(
			observability.Recoverer(logger)(mux),
		),
	)

	server := &http.Server{
		Addr:              cfg.ServerAddr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      20 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	// Run the server in the background so the main goroutine can wait for
	// either a server failure or an OS shutdown signal.
	serverErr := make(chan error, 1)
	go func() {
		logger.Info("api listening", "addr", cfg.ServerAddr)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErr <- err
		}
	}()

	shutdown := make(chan os.Signal, 1)
	signal.Notify(shutdown, os.Interrupt, syscall.SIGTERM)

	select {
	case err := <-serverErr:
		logger.Error("http server", "error", err)
		return
	case sig := <-shutdown:
		logger.Info("shutdown requested", "signal", sig.String())
	}

	// Give in-flight requests a bounded window to finish before the process exits.
	shutdownCtx, cancelShutdown := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancelShutdown()

	if err := server.Shutdown(shutdownCtx); err != nil {
		logger.Error("shutdown http server", "error", err)
	}
}
