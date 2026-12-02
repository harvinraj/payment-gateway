# Payment Gateway (`payment-gateway`)

A production-oriented payment gateway built in Go as a modular monolith using standard-library `net/http` (`http.ServeMux`), PostgreSQL 16 (`pgx/v5`), and Redis (`go-redis/v9`).

## Architecture & Package Layout

The codebase follows a layered package design that keeps `cmd/gateway/main.go` focused on process signals and graceful shutdown while domain modules encapsulate their own wiring and routes:

```text
payment-gateway/
├── cmd/
│   └── gateway/
│       └── main.go              # Signal handling, config load, app lifecycle, graceful HTTP shutdown
├── internal/
│   ├── app/
│   │   └── app.go               # Composes platform store, domain modules, and route registrars
│   ├── payment/
│   │   ├── payment.go           # Domain entity, status constants, allowed state transitions, domain errors
│   │   ├── service.go           # Input validation, ID generation, domain orchestration
│   │   ├── repository.go        # PostgreSQL pgx/v5 persistence and SQL error translation
│   │   ├── handler.go           # HTTP request/response handling (delegates to Service)
│   │   ├── dto.go               # Request/response DTOs and response mappers
│   │   ├── helper.go            # JSON serialization and error helpers
│   │   └── router.go            # Payment Module wiring and route registration
│   └── platform/
│       ├── config.go            # Environment configuration loading and validation
│       └── store.go             # pgxpool and Redis client initialization, pings, and cleanup
├── Dockerfile                   # Multi-stage build for the payment-gateway binary
└── docker-compose.yml           # Local orchestration for gateway, PostgreSQL, and Redis
```

## Implemented Flow: Payment Lifecycle

Monetary amounts are represented in minor units (`BIGINT` in PostgreSQL, `int64` in Go) paired with 3-letter ISO currency codes.

Supported status transitions:
* `PENDING` -> `AUTHORIZED`, `FAILED`
* `AUTHORIZED` -> `CAPTURED`, `FAILED`
* `CAPTURED` -> `REFUNDED`

### Endpoints

| Method | Path | Description | Request Body |
| :--- | :--- | :--- | :--- |
| `GET` | `/healthz` | Health check endpoint | None |
| `POST` | `/payments` | Create a new payment in `PENDING` status | `{"merchant_id":"...","payment_reference":"...","amount_minor":2500,"currency":"MYR"}` |
| `GET` | `/payments/{id}` | Fetch payment details by ID | Path parameter `{id}` |
| `POST` | `/payments/status` | Transition a payment's status | `{"id":"...","status":"AUTHORIZED"}` |

## Running with Docker Compose

1. Start PostgreSQL, Redis, and the gateway service:
   ```bash
   docker compose up --build -d
   ```

2. Check service status and logs:
   ```bash
   docker compose ps
   docker compose logs -f gateway
   ```

3. Smoke-test the payment endpoints:
   ```bash
   curl -i http://localhost:8080/healthz

   curl -i -X POST http://localhost:8080/payments \
     -H "Content-Type: application/json" \
     -d '{
       "merchant_id": "merch_001",
       "payment_reference": "pay_ref_0001",
       "amount_minor": 2500,
       "currency": "MYR"
     }'

   curl -i http://localhost:8080/payments/<payment_id>

   curl -i -X POST http://localhost:8080/payments/status \
     -H "Content-Type: application/json" \
     -d '{
       "id": "<payment_id>",
       "status": "AUTHORIZED"
     }'
   ```

## Roadmap (Next Flows)

* **Idempotency:** Request deduplication and response caching via `idempotency_keys`
* **Double-Entry Ledger:** Balanced debit/credit postings across `ledger_accounts`, `journal_entries`, and `ledger_postings`
* **Payouts & Outbox:** Outbound merchant disbursements (`payouts`) and transactional event publishing (`outbox_events`)