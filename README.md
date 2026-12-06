# AurixPay Lite

A small-scale full-stack digital payment application built with **Vue 3**, **Go (Gin + GORM)** across two services, **PostgreSQL 18**, **Redis 7** (caching, streams, and rate limiting), **OpenSearch**, and an **Nginx HTTPS** reverse proxy.

## Tech Stack

- **Frontend (`client/`)**: Vue 3, TypeScript, Pinia, Vue Router, Zod, Tailwind CSS v4, Vite
- **Account & Transaction Service (`account-service/`)**: Go 1.27, Gin, GORM, JWT (`HS256`), `bcrypt`
- **Audit & Notification Service (`audit-service/`)**: Go 1.27, Gin, GORM, Redis Streams consumer group
- **Database**: PostgreSQL 18 (`uuidv7()` primary keys, `NUMERIC(18,2)` balances/amounts, row-level `FOR UPDATE` locking)
- **Cache, Queue & Rate Limiting**: Redis 7 (`dashboard:<user_id>` cache-aside, `aurixpay:transfers` Redis Stream, login IP rate limiter)
- **Search**: OpenSearch 2 (transaction search by beneficiary name, reference number, or amount with PostgreSQL `ILIKE` fallback)
- **Gateway & TLS**: Nginx serving the SPA and reverse-proxying both services over local HTTPS (`https://localhost:8443`)

---

## Quick Start (Docker Compose — Recommended)

### Prerequisites
- Docker Desktop (or Docker Engine + Docker Compose v2) with at least **4 GB RAM** allocated

### Start the Full Stack
From the repository root:

```bash
docker compose up --build
```

What happens automatically on startup:
1. PostgreSQL 18, Redis 7, and OpenSearch start and pass healthchecks.
2. `account-service` runs schema migrations, seeds demo users/accounts/transactions, backfills the OpenSearch index, and starts on `:8000`.
3. `audit-service` runs its migrations, starts the Redis Streams consumer (`audit-service-group`), and listens on `:8001`.
4. `web` builds the Vue app, generates a self-signed TLS certificate inside the container (no private keys are committed to git), and serves HTTPS on port **`8443`**.

### Open the Application
- **Web App (HTTPS)**: https://localhost:8443
- **Interactive OpenAPI / Swagger UI**: https://localhost:8443/docs
- **Health Check**: https://localhost:8443/health

> **Self-signed certificate note:** On first visit to `https://localhost:8443`, your browser will warn about the self-signed certificate (`NET::ERR_CERT_AUTHORITY_INVALID`). Click **Advanced → Proceed to localhost** to continue.

*(Optional)* Copy `.env.example` to `.env` before running `docker compose up` if you want to customize database credentials, `JWT_SECRET`, or host ports.

---

## Seeded Test Credentials

| Role | Email | Password | Account Number | Starting Balance |
| :--- | :--- | :--- | :--- | :--- |
| **Customer** | `alice@aurixpay.com` | `Customer@123` | `AXP100000001` | `$5,000.00` |
| **Customer** | `bob@aurixpay.com` | `Customer@123` | `AXP100000002` | `$2,500.00` |
| **Staff** | `staff@aurixpay.com` | `Staff@123` | — | — |

The login screen also includes quick-fill buttons for the Customer and Staff demo accounts.

---

## Running Unit Tests

### Backend Unit Tests (Go)
Covers transfer business rules (balance checks, precision validation, self-transfer guard, missing beneficiary, event publishing) and `POST /api/v1/transfers` HTTP status codes (`201`, `400`, `401`, `422`):

```bash
cd account-service
go test -v ./...
```

### Frontend Unit Tests (Vitest)
Covers view rendering and Zod validation schemas (login, transfer balance/precision rules, staff date/amount filters):

```bash
cd client
bunx vitest run
```

---

## Local Development (Running Apps Outside Docker)

If PostgreSQL 18, Redis, and OpenSearch are running locally:

```bash
# 1. Account Service (:8000)
cd account-service
cp .env.example .env
go run ./scripts migrate
go run ./scripts seed
go run ./cmd/api

# 2. Audit Service (:8001)
cd audit-service
cp .env.example .env
go run ./script migrate
go run ./cmd/audit

# 3. Vue Client (:5173, proxies /api to :8000 and :8001)
cd client
bun install
bun run dev
```

In local dev, Swagger UI is available at `http://localhost:8000/docs`, and `docs/openapi.yaml` + `docs/openapi.json` are kept in sync automatically when `account-service` starts in debug mode.

---

## Project Documentation & Artifacts

- **Architecture & Design Note**: [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md)
- **PostgreSQL Schema & Index Rationale**: [docs/schema.sql](docs/schema.sql)
- **OpenAPI 3.0 Specification (YAML / JSON)**: [docs/openapi.yaml](docs/openapi.yaml) | [docs/openapi.json](docs/openapi.json)
