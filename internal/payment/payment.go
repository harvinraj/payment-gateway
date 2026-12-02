package payment

import (
	"errors"
	"fmt"
	"time"
)

type Status string

const (
	PaymentStatusPending    Status = "PENDING"
	PaymentStatusAuthorized Status = "AUTHORIZED"
	PaymentStatusCaptured   Status = "CAPTURED"
	PaymentStatusFailed     Status = "FAILED"
	PaymentStatusRefunded   Status = "REFUNDED"
)

var (
	ErrInvalidAmount     = errors.New("invalid_amount: Amount must be greater than zero")
	ErrInvalidCurrency   = errors.New("invalid_currency: Currency must be a 3-letter ISO code")
	ErrInvalidTransition = errors.New("invalid_status: Invalid payment status transition")
	ErrInvalidStatus     = errors.New("invalid payment status")
)

var allowedTransitions = map[Status]map[Status]bool{
	PaymentStatusPending: {
		PaymentStatusAuthorized: true,
		PaymentStatusFailed:     true,
	},
	PaymentStatusAuthorized: {
		PaymentStatusCaptured: true,
		PaymentStatusFailed:   true,
	},
	PaymentStatusCaptured: {
		PaymentStatusRefunded: true,
	},
	PaymentStatusFailed:   {},
	PaymentStatusRefunded: {},
}

type Payment struct {
	ID               string    `json:"id"`
	MerchantID       string    `json:"merchant_id"`
	PaymentReference string    `json:"payment_reference"`
	AmountMinor      int64     `json:"amount_minor"`
	Currency         string    `json:"currency"`
	Status           Status    `json:"status"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

func NewPayment(id, merchantID, paymentReference string, amount int64, currency string) (*Payment, error) {

	if amount <= 0 {
		return nil, ErrInvalidAmount
	}
	if len(currency) != 3 {
		return nil, ErrInvalidCurrency
	}

	return &Payment{
		ID:               id,
		MerchantID:       merchantID,
		PaymentReference: paymentReference,
		AmountMinor:      amount,
		Currency:         currency,
		Status:           PaymentStatusPending,
		CreatedAt:        time.Now().UTC(),
		UpdatedAt:        time.Now().UTC(),
	}, nil
}

func (p *Payment) TransitionTo(next Status, now time.Time) error {
	if !isValidStatus(next) {
		return fmt.Errorf("%w: %s", ErrInvalidStatus, next)
	}
	if !allowedTransitions[p.Status][next] {
		return fmt.Errorf("%w: from %s to %s", ErrInvalidTransition, p.Status, next)
	}

	p.Status = next
	p.UpdatedAt = now.UTC()
	return nil
}

func isValidStatus(s Status) bool {
	switch s {
	case PaymentStatusPending, PaymentStatusAuthorized, PaymentStatusCaptured, PaymentStatusFailed, PaymentStatusRefunded:
		return true
	default:
		return false
	}
}
