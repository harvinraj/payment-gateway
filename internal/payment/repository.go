package payment

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrPaymentNotFound    = errors.New("payment not found")
	ErrDuplicateReference = errors.New("duplicate payment reference")
)

type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func (r *Repository) Create(ctx context.Context, p *Payment) error {
	const query = `
		INSERT INTO payments (
			id, merchant_id, payment_reference, amount_minor, currency, status, created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8
		)
	`

	_, err := r.pool.Exec(
		ctx,
		query,
		p.ID,
		p.MerchantID,
		p.PaymentReference,
		p.AmountMinor,
		p.Currency,
		string(p.Status),
		p.CreatedAt,
		p.UpdatedAt,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" { // unique_violation
			return fmt.Errorf("%w: %s", ErrDuplicateReference, p.PaymentReference)
		}
		return fmt.Errorf("insert payment: %w", err)
	}

	return nil
}

func (r *Repository) GetByID(ctx context.Context, id string) (*Payment, error) {
	const query = `
		SELECT id, merchant_id, payment_reference, amount_minor, currency, status, created_at, updated_at
		FROM payments
		WHERE id = $1
	`

	var p Payment
	var status string

	err := r.pool.QueryRow(ctx, query, id).Scan(
		&p.ID,
		&p.MerchantID,
		&p.PaymentReference,
		&p.AmountMinor,
		&p.Currency,
		&status,
		&p.CreatedAt,
		&p.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrPaymentNotFound
		}
		return nil, fmt.Errorf("query payment by id: %w", err)
	}

	p.Status = Status(status)
	return &p, nil
}

func (r *Repository) UpdateStatus(ctx context.Context, id string, next Status, updatedAt time.Time) error {
	const query = `
		UPDATE payments
		SET status = $2, updated_at = $3
		WHERE id = $1
	`

	tag, err := r.pool.Exec(ctx, query, id, string(next), updatedAt.UTC())
	if err != nil {
		return fmt.Errorf("update payment status: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrPaymentNotFound
	}

	return nil
}
