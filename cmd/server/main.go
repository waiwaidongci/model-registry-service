package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/ali/go-0821/model-registry-service/internal/config"
	"github.com/ali/go-0821/model-registry-service/internal/model/adapter"
	"github.com/ali/go-0821/model-registry-service/internal/model/application"
	"github.com/ali/go-0821/model-registry-service/internal/model/infrastructure"
	"github.com/ali/go-0821/model-registry-service/internal/platform/httpx"
	"github.com/ali/go-0821/model-registry-service/internal/platform/logging"
)

func main() {
	cfg := config.Load()
	log := logging.New(cfg.LogLevel)
	repo := infrastructure.NewMemoryRepository()
	verifier := infrastructure.HMACVerifier{Secret: cfg.SignatureSecret, Required: cfg.SignatureRequired}
	svc := application.NewService(repo, infrastructure.StaticArtifactStore{}, verifier, &infrastructure.MemoryBus{}, infrastructure.NewMemoryCache())
	mux := http.NewServeMux()
	adapter.NewHandler(svc).Routes(mux)
	metrics := httpx.NewMetrics()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) { httpx.JSON(w, 200, map[string]string{"status": "ok"}) })
	mux.HandleFunc("/readyz", func(w http.ResponseWriter, _ *http.Request) {
		if cfg.Ready {
			httpx.JSON(w, 200, map[string]string{"status": "ready"})
			return
		}
		httpx.JSON(w, 503, map[string]string{"status": "not_ready"})
	})
	mux.HandleFunc("/metrics", metrics.Handler)
	server := &http.Server{Addr: cfg.Addr, Handler: httpx.Middleware{Metrics: metrics, Logger: log}.Chain(mux), ReadTimeout: cfg.ReadTimeout, WriteTimeout: cfg.WriteTimeout}
	go func() {
		log.Info("server_started", map[string]any{"addr": cfg.Addr})
		if e := server.ListenAndServe(); e != nil && !errors.Is(e, http.ErrServerClosed) {
			log.Error("server_failed", map[string]any{"error": e.Error()})
		}
	}()
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	<-sig
	ctx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
	defer cancel()
	_ = server.Shutdown(ctx)
	log.Info("server_stopped", nil)
}
