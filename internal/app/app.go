package app

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/harvinraj/payment-gateway/internal/payment"
	"github.com/harvinraj/payment-gateway/internal/platform"
)

type routeRegistrar interface {
	RegisterRoutes(mux *http.ServeMux)
}

type App struct {
	Handler http.Handler
	store   *platform.Store
}

func New(ctx context.Context, cfg platform.Config, logger *slog.Logger) (*App, error) {
	store, err := platform.NewStore(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("init store: %w", err)
	}

	mux := http.NewServeMux()
	registerHealthRoute(mux, logger)

	paymentModule := payment.NewModule(store.DB, logger)

	registrars := []routeRegistrar{
		paymentModule,
	}

	for _, r := range registrars {
		if r != nil {
			r.RegisterRoutes(mux)
		}
	}

	return &App{
		Handler: mux,
		store:   store,
	}, nil
}

func registerHealthRoute(mux *http.ServeMux, logger *slog.Logger) {
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		logger.Info("health_check", "status", "ok")

		if err := json.NewEncoder(w).Encode(map[string]string{"status": "ok"}); err != nil {
			logger.Error("health_encode_failed", "error", err.Error())
		}
	})
}

func (a *App) Close() {
	if a == nil || a.store == nil {
		return
	}
	a.store.Close()
}
