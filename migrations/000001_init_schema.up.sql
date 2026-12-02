BEGIN;

CREATE TABLE idempotency_keys (
    id              BIGSERIAL PRIMARY KEY,
    merchant_id     VARCHAR(64) NOT NULL,
    idempotency_key VARCHAR(128) NOT NULL,
    request_hash    CHAR(64) NOT NULL,
    response_status INTEGER NOT NULL,
    response_body   JSONB NOT NULL,
    expires_at      TIMESTAMPTZ NOT NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_idempotency_merchant_key UNIQUE (merchant_id, idempotency_key),
    CONSTRAINT chk_idempotency_status_code CHECK (response_status BETWEEN 100 AND 599)
);

CREATE TABLE payments (
    id                UUID PRIMARY KEY,
    merchant_id       VARCHAR(64) NOT NULL,
    payment_reference VARCHAR(128) NOT NULL,
    amount_minor      BIGINT NOT NULL,
    currency          CHAR(3) NOT NULL,
    status            VARCHAR(32) NOT NULL,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_payments_reference UNIQUE (payment_reference),
    CONSTRAINT chk_payments_amount_positive CHECK (amount_minor > 0),
    CONSTRAINT chk_payments_status CHECK (
        status IN ('PENDING', 'AUTHORIZED', 'CAPTURED', 'FAILED', 'REFUNDED')
    )
);

CREATE TABLE ledger_accounts (
    id           UUID PRIMARY KEY,
    owner_type   VARCHAR(32) NOT NULL,
    owner_id     VARCHAR(64) NOT NULL,
    currency     CHAR(3) NOT NULL,
    account_type VARCHAR(32) NOT NULL,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_ledger_account_identity UNIQUE (owner_type, owner_id, currency, account_type),
    CONSTRAINT chk_ledger_account_type CHECK (
        account_type IN ('ASSET', 'LIABILITY', 'REVENUE')
    )
);

CREATE TABLE journal_entries (
    id              UUID PRIMARY KEY,
    reference_type  VARCHAR(32) NOT NULL,
    reference_id    UUID NOT NULL,
    idempotency_key VARCHAR(128) NOT NULL,
    posted_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_journal_idempotency UNIQUE (idempotency_key)
);

CREATE TABLE ledger_postings (
    id               UUID PRIMARY KEY,
    journal_entry_id UUID NOT NULL REFERENCES journal_entries (id) ON DELETE RESTRICT,
    account_id       UUID NOT NULL REFERENCES ledger_accounts (id) ON DELETE RESTRICT,
    direction        VARCHAR(16) NOT NULL,
    amount_minor     BIGINT NOT NULL,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT chk_posting_direction CHECK (direction IN ('DEBIT', 'CREDIT')),
    CONSTRAINT chk_posting_amount_positive CHECK (amount_minor > 0)
);

CREATE TABLE payouts (
    id                     UUID PRIMARY KEY,
    merchant_id            VARCHAR(64) NOT NULL,
    payout_reference       VARCHAR(128) NOT NULL,
    destination_account_ref VARCHAR(128) NOT NULL,
    amount_minor           BIGINT NOT NULL,
    currency               CHAR(3) NOT NULL,
    status                 VARCHAR(32) NOT NULL,
    created_at             TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at             TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_payouts_reference UNIQUE (payout_reference),
    CONSTRAINT chk_payouts_amount_positive CHECK (amount_minor > 0),
    CONSTRAINT chk_payouts_status CHECK (
        status IN ('PENDING', 'PROCESSING', 'SUCCEEDED', 'FAILED', 'REVERSED')
    )
);

CREATE TABLE outbox_events (
    id             UUID PRIMARY KEY,
    aggregate_type VARCHAR(32) NOT NULL,
    aggregate_id   UUID NOT NULL,
    event_type     VARCHAR(64) NOT NULL,
    payload        JSONB NOT NULL,
    status         VARCHAR(32) NOT NULL DEFAULT 'PENDING',
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    published_at   TIMESTAMPTZ,
    CONSTRAINT chk_outbox_status CHECK (status IN ('PENDING', 'PUBLISHED', 'FAILED'))
);

-- Lookup & reporting indexes
CREATE INDEX idx_payments_merchant_created
    ON payments (merchant_id, created_at DESC);

CREATE INDEX idx_payouts_merchant_created
    ON payouts (merchant_id, created_at DESC);

CREATE INDEX idx_ledger_postings_account_created
    ON ledger_postings (account_id, created_at DESC);

CREATE INDEX idx_ledger_postings_journal_entry
    ON ledger_postings (journal_entry_id);

-- Partial index for outbox relay polling (FOR UPDATE SKIP LOCKED)
CREATE INDEX idx_outbox_pending_created
    ON outbox_events (created_at ASC)
    WHERE status = 'PENDING';

CREATE INDEX idx_idempotency_expires_at
    ON idempotency_keys (expires_at);

COMMIT;