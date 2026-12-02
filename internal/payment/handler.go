package payment

import (
	"encoding/json"
	"log/slog"
	"net/http"
)

type Handler struct {
	service *Service
	logger  *slog.Logger
}

func NewHandler(service *Service, logger *slog.Logger) *Handler {
	return &Handler{
		service: service,
		logger:  logger,
	}
}

func (h *Handler) CreatePayment(w http.ResponseWriter, r *http.Request) {
	var req CreatePaymentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.Error("create_payment_decode_error", "error", err.Error())
		writeJSONError(w, http.StatusBadRequest, "create_payment: invalid JSON payload")
		return
	}

	p, err := h.service.CreatePayment(r.Context(), req.MerchantID, req.PaymentReference, req.Amount, req.Currency)
	if err != nil {
		h.logger.Error("create_payment_error", "error", err.Error())
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	h.logger.Info("payment_created", "payment_id", p.ID, "merchant_id", p.MerchantID, "payment_reference", p.PaymentReference)
	writeJSON(w, http.StatusCreated, ToPaymentResponse(p))
}

func (h *Handler) GetPaymentByID(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	p, err := h.service.GetPaymentByID(r.Context(), id)
	if err != nil {
		h.logger.Error("get_payment_error", "error", err.Error())
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	h.logger.Info("payment_fetched", "payment_id", p.ID, "merchant_id", p.MerchantID, "payment_reference", p.PaymentReference)
	writeJSON(w, http.StatusOK, ToPaymentResponse(p))
}

func (h *Handler) UpdatePaymentStatus(w http.ResponseWriter, r *http.Request) {

	var req UpdatePaymentStatusRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.Error("update_payment_status_decode_error", "error", err.Error())
		writeJSONError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}

	p, err := h.service.UpdateStatus(r.Context(), req.ID, req.Status)
	if err != nil {
		h.logger.Error("update_payment_status_error", "error", err.Error())
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	h.logger.Info("payment_status_updated", "payment_id", p.ID, "status", p.Status)
	writeJSON(w, http.StatusOK, ToPaymentResponse(p))
}
