package payment

import (
	"log/slog"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Module struct {
	repo    *Repository
	service *Service
	handler *Handler
}

func NewModule(db *pgxpool.Pool, logger *slog.Logger) *Module {
	repo := NewRepository(db)
	service := NewService(repo)
	handler := NewHandler(service, logger)

	return &Module{
		repo:    repo,
		service: service,
		handler: handler,
	}
}

func (m *Module) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /payments", m.handler.CreatePayment)
	mux.HandleFunc("GET /payments/{id}", m.handler.GetPaymentByID)
	mux.HandleFunc("POST /payments/status", m.handler.UpdatePaymentStatus)
}
