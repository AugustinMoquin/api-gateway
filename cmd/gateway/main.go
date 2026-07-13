package main

import (
	"context"
	"flag"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/AugustinMoquin/api-gateway/internal/config"
	"github.com/AugustinMoquin/api-gateway/internal/middleware"
	"github.com/AugustinMoquin/api-gateway/internal/proxy"
)

func main() {
	configPath := flag.String("config", "config.yaml", "path to config file")
	flag.Parse()

	cfg, err := config.Load(*configPath)
	if err != nil {
		slog.Error("load config", "err", err)
		os.Exit(1)
	}

	router, err := proxy.New(cfg.Routes)
	if err != nil {
		slog.Error("build router", "err", err)
		os.Exit(1)
	}

	auth := middleware.NewAPIKeyAuth(cfg.APIKeys)
	limiter := middleware.NewRateLimiter(cfg.RateLimit.RequestsPerSecond, cfg.RateLimit.Burst)

	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("ok"))
	})
	// Proxy traffic goes through auth -> rate limit -> router.
	mux.Handle("/", auth.Wrap(limiter.Wrap(router)))

	srv := &http.Server{
		Addr:              cfg.Listen,
		Handler:           middleware.Logging(mux),
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		slog.Info("gateway listening", "addr", cfg.Listen)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("server", "err", err)
			os.Exit(1)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		slog.Error("shutdown", "err", err)
	}
}
