package payment

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
)

var (
	ErrMissingMerchantID = errors.New("missing_merchant_id: Merchant ID is required")
	ErrMissingReference  = errors.New("missing_payment_reference: Payment Reference is required")
	ErrMissingPaymentID  = errors.New("missing_payment_id: Payment ID is required")
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) CreatePayment(ctx context.Context, merchantID, reference string, amountMinor int64, currency string) (*Payment, error) {
	if merchantID == "" {
		return nil, ErrMissingMerchantID
	}
	if reference == "" {
		return nil, ErrMissingReference
	}

	p, err := NewPayment(uuid.NewString(), merchantID, reference, amountMinor, currency)
	if err != nil {
		return nil, err
	}

	if err := s.repo.Create(ctx, p); err != nil {
		return nil, err
	}

	return p, nil
}

func (s *Service) GetPaymentByID(ctx context.Context, id string) (*Payment, error) {
	if id == "" {
		return nil, ErrMissingPaymentID
	}

	p, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	return p, nil
}

func (s *Service) UpdateStatus(ctx context.Context, id string, next Status) (*Payment, error) {
	if id == "" {
		return nil, ErrMissingPaymentID
	}
	if !isValidStatus(next) {
		return nil, fmt.Errorf("%w: %s", ErrInvalidStatus, next)
	}

	p, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("fetch payment for status update: %w", err)
	}

	if err := p.TransitionTo(next, time.Now().UTC()); err != nil {
		return nil, err
	}

	if err := s.repo.UpdateStatus(ctx, p.ID, p.Status, p.UpdatedAt); err != nil {
		return nil, err
	}

	return p, nil
}
