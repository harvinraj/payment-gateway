package payment

import "time"

type CreatePaymentRequest struct {
	MerchantID       string `json:"merchant_id"`
	PaymentReference string `json:"payment_reference"`
	Amount           int64  `json:"amount"`
	Currency         string `json:"currency"`
}

type UpdatePaymentStatusRequest struct {
	ID     string `json:"id"`
	Status Status `json:"status"`
}

type PaymentResponse struct {
	ID               string    `json:"id"`
	MerchantID       string    `json:"merchant_id"`
	PaymentReference string    `json:"payment_reference"`
	Amount           int64     `json:"amount"`
	Currency         string    `json:"currency"`
	Status           Status    `json:"status"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

func ToPaymentResponse(p *Payment) PaymentResponse {
	return PaymentResponse{
		ID:               p.ID,
		MerchantID:       p.MerchantID,
		PaymentReference: p.PaymentReference,
		Amount:           p.AmountMinor,
		Currency:         p.Currency,
		Status:           p.Status,
		CreatedAt:        p.CreatedAt,
		UpdatedAt:        p.UpdatedAt,
	}
}
