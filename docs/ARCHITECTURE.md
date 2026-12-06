# AurixPay Lite — Architecture & Design Note

## 1. System Overview & Service Diagram

AurixPay Lite uses a **two-service backend** behind a single **HTTPS Nginx gateway**:

1. **`account-service` (`:8000`)**: Owns authentication, customer accounts, saved beneficiaries, atomic money transfers, OpenSearch transaction indexing/search, Redis dashboard caching, and staff transaction review (`flag` / `approve`).
2. **`audit-service` (`:8001`)**: Independently consumes `transfer.completed` events from Redis Streams to persist immutable audit logs and customer notifications, exposing read/mark-read endpoints for staff and customers.

```mermaid
flowchart LR
  Browser["Vue 3 SPA (Browser)"] -- "HTTPS :8443" --> Gateway["Nginx TLS Gateway"]
  Gateway -- "/api/v1/auth, /dashboard,\n/beneficiaries, /transfers,\n/transactions, /staff, /docs" --> AccountSvc["account-service (:8000)"]
  Gateway -- "/api/v1/audit-logs,\n/api/v1/notifications" --> AuditSvc["audit-service (:8001)"]

  AccountSvc -- "ACID Read/Write" --> PG[("PostgreSQL 18")]
  AuditSvc -- "Audit & Notification Tables" --> PG

  AccountSvc -- "Cache + Rate Limit + XADD" --> Redis[("Redis 7")]
  Redis -- "XREADGROUP (aurixpay:transfers)" --> AuditSvc

  AccountSvc -- "Index & Search" --> OS[("OpenSearch 2")]
```

Both Go services follow an identical layered package layout (`handler` → `service` → `repository` + DTOs + centralized `ErrorHandler` and JWT/role middlewares) so concerns stay separated and business logic can be unit-tested with in-memory mocks.

---

## 2. Money Transfer Data Flow

```mermaid
sequenceDiagram
  actor C as Customer
  participant GW as Nginx HTTPS
  participant AS as account-service
  participant PG as PostgreSQL 18
  participant RD as Redis 7
  participant OS as OpenSearch 2
  participant AU as audit-service

  C->>GW: POST /api/v1/transfers (JWT)
  GW->>AS: Forward request
  AS->>AS: Validate JWT, customer role, >0 amount, <=2 decimals
  AS->>PG: Check sender account & beneficiary ownership
  AS->>PG: BEGIN + SELECT sender FOR UPDATE
  PG-->>AS: Locked sender balance
  AS->>PG: UPDATE sender balance (-amount)
  opt Recipient is an internal AurixPay account
    AS->>PG: SELECT recipient FOR UPDATE + UPDATE balance (+amount)
  end
  AS->>PG: INSERT transaction (AXP-YYYYMMDD-XXXX, status=completed) + COMMIT
  AS->>RD: DEL dashboard:<sender_id> (and dashboard:<recipient_id>)
  AS->>RD: XADD aurixpay:transfers (transfer.completed JSON)
  AS->>OS: PUT /transactions/_doc/<id>?refresh=wait_for
  AS-->>C: 201 Created (Transaction JSON)

  RD-->>AU: XREADGROUP audit-service-group
  AU->>PG: INSERT audit_logs & notifications (ON CONFLICT DO NOTHING)
  AU->>RD: XACK message
```

---

## 3. Database Schema & Index Rationale

Full DDL is provided in [docs/schema.sql](schema.sql). Both services share a single PostgreSQL 18 instance for lightweight local orchestration while maintaining **strict table ownership** (no cross-service writes or joins):

- **`account-service` tables**:
  - `users`: `id` (`uuidv7()`), unique `email`, `bcrypt` `password_hash`, `role` (`CHECK (role IN ('customer', 'staff'))`), `is_active`.
  - `accounts`: `id`, unique `user_id` (`ON DELETE CASCADE`), unique `account_number` (`AXP...`), `balance` (`NUMERIC(18,2)` with `CHECK (balance >= 0)`), `currency`.
  - `beneficiaries`: `id`, `user_id`, `name`, `account_number`, `bank_name`, unique `(user_id, account_number)`.
  - `transactions`: `id`, unique `reference_number`, `sender_account_id` (`ON DELETE RESTRICT`), nullable `beneficiary_id` (`ON DELETE SET NULL`), snapshot `beneficiary_name` & `beneficiary_account_number` (so deleting a beneficiary never breaks historical records), `amount` (`CHECK (amount > 0)`), `status` (`completed`, `flagged`, `approved`), `reviewed_by`, `reviewed_at`, `created_at`.
- **`audit-service` tables**:
  - `audit_logs`: unique `(transaction_id, event_type)` for idempotent event consumption.
  - `notifications`: unique `(user_id, transaction_id)` for idempotent sender/recipient alerts.

### Key Indexes

1. **`idx_transactions_sender_created` on `transactions (sender_account_id, created_at DESC)`**: Satisfies both `GET /api/v1/dashboard` ("last 5 transactions") and paginated `GET /api/v1/transactions` via an index scan in reverse chronological order without sorting all customer rows.
2. **`idx_transactions_status_created` on `transactions (status, created_at DESC)`**: Accelerates staff review filtering by status (`flagged` / `approved` / `completed`) ordered newest-first.
3. **`idx_transactions_amount` & `idx_transactions_created_at`**: Support staff amount-range (`min_amount` / `max_amount`) and date-range (`from` / `to`) filters.
4. **`idx_notif_user_created` on `notifications (user_id, created_at DESC)`**: Serves customer notification feeds ordered newest-first.

---

## 4. Redis Caching, Rate Limiting & Queue Choice

### Caching & Invalidation

- **Cached resource**: `GET /api/v1/dashboard` stores the serialized `DashboardResponse` under `dashboard:<user_id>` with a **5-minute TTL** (cache-aside).
- **Invalidation**: Explicit `DEL` after DB commit whenever:
  1. A transfer completes (`dashboard:<sender_user_id>`, plus `dashboard:<recipient_user_id>` for internal AurixPay transfers).
  2. A staff member flags or approves a transaction (`dashboard:<owner_user_id>`).
     Deleting rather than overwriting avoids out-of-order cache race conditions; if Redis is unavailable, `account-service` logs a warning and falls back to PostgreSQL.
- **Login rate limiting**: `POST /api/v1/auth/login` enforces 10 requests/minute per client IP (`ratelimit:login:<ip>`) via `INCR` + `EXPIRE`, returning `429 Too Many Requests` with `Retry-After`.

### Why Redis Streams Instead of Kafka

I chose **Redis Streams** (`XADD`, `XREADGROUP`, `XACK`) over Apache Kafka for three practical reasons:

1. **Host memory budget**: Development and evaluation run the full stack (`PostgreSQL` + `Redis` + JVM-based `OpenSearch` + two Go services + Nginx) on an **8 GB RAM** machine. Running a second JVM broker for Kafka alongside OpenSearch introduces heavy memory contention and slow container startup.
2. **Operational simplicity**: Redis is already required for dashboard caching; reusing Redis Streams keeps `docker compose up --build` fast and reliable without extra broker bootstrap coordination.
3. **Consumer-group durability**: Unlike Pub/Sub, Redis Streams persists an append-only log (`MAXLEN ~ 10000`) with consumer groups and a Pending Entries List (`PEL`). On startup, `audit-service` drains pending messages (`"0"`) before reading new arrivals (`">"`), only calling `XACK` after its PostgreSQL transaction commits with `ON CONFLICT DO NOTHING`.
4. **Upgrade path**: Publishing sits behind the `events.Publisher` interface (`internal/events/publisher.go`), so swapping Redis Streams for Kafka when multi-day disk retention or multi-partition throughput is needed requires no changes to transfer domain logic.

---

## 5. OpenSearch Indexing & Sync Strategy

Customer search (`GET /api/v1/transactions?q=...`) queries the `transactions` OpenSearch index:

1. **Startup backfill (`SyncTransactionsFromDB`)**: On boot, `account-service` ensures the `transactions` index mapping exists and bulk-upserts (`POST /_bulk?refresh=true`) existing PostgreSQL rows—making seeded transactions immediately searchable.
2. **Write-through sync**: Whenever `Transfer` creates a transaction or `ReviewTransaction` updates its status (`flagged` / `approved`), `account-service` upserts `/transactions/_doc/<tx_id>?refresh=wait_for` using the transaction UUID as `_id` (idempotent).
3. **Tenant-isolated search & fallback**: Queries apply a strict `term` filter on `sender_account_id` and match across `beneficiary_name`, `reference_number`, formatted `amount_text` (`"125.50"`), and numeric `amount`. If OpenSearch is unreachable, `account-service` logs a warning and falls back transparently to parameterized PostgreSQL `ILIKE` queries.

---

## 6. Assumptions, Known Limitations & What I Would Improve Next

- **Assumptions**:
  - Single-currency (`USD`) customer accounts (one primary wallet per customer; newly registered users start at `$0.00` while seeded customers start with funded balances).
  - Transfers to non-AurixPay account numbers (`EXT...`) debit the sender immediately as simulated external payouts, while transfers to internal `AXP...` accounts credit the recipient atomically in the same DB transaction.
- **Known Limitations & Next Steps**:
  1. **Exact fixed-point types in Go**: PostgreSQL stores `NUMERIC(18,2)` and Go converts amounts via `math.Round(x * 100)` integer-cent checks; migrating Go fields to `int64` minor units (cents) or `shopspring/decimal` throughout would eliminate `float64` handling entirely.
  2. **Transactional Outbox pattern**: Redis Stream publishing and OpenSearch indexing happen right after the PostgreSQL transaction commits. If `account-service` crashes between commit and `XAdd`/index, that event can be missed. Writing an `outbox_events` row in the same DB transaction and relaying asynchronously would guarantee at-least-once delivery to both Redis Streams/Kafka and OpenSearch.
  3. **Deterministic lock ordering on internal transfers**: Locking sender and recipient accounts sorted by `account.id ASC` inside `ExecuteTransfer` would prevent potential deadlocks if two users transfer to each other at the exact same millisecond.
  4. **Token lifecycle & dedicated DBs**: Shortening access token TTL with refresh-token rotation/revocation in Redis, and splitting `audit-service` onto its own PostgreSQL database instance in production.
