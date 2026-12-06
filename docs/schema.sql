

-- 1. Account / Transaction Service Tables (`account-service`)

CREATE TABLE IF NOT EXISTS users (
    id            UUID PRIMARY KEY DEFAULT uuidv7(),
    full_name     VARCHAR(100) NOT NULL,
    email         VARCHAR(255) NOT NULL UNIQUE,
    password_hash VARCHAR(255) NOT NULL,
    role          VARCHAR(20)  NOT NULL DEFAULT 'customer'
                  CHECK (role IN ('customer', 'staff')),
    is_active     BOOLEAN      NOT NULL DEFAULT TRUE,
    created_at    TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS accounts (
    id             UUID           PRIMARY KEY DEFAULT uuidv7(),
    user_id        UUID           NOT NULL UNIQUE REFERENCES users(id) ON DELETE CASCADE,
    account_number VARCHAR(20)    NOT NULL UNIQUE,
    balance        NUMERIC(18, 2) NOT NULL DEFAULT 0.00
                   CHECK (balance >= 0),
    currency       VARCHAR(3)     NOT NULL DEFAULT 'USD',
    created_at     TIMESTAMPTZ    NOT NULL DEFAULT NOW(),
    updated_at     TIMESTAMPTZ    NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS beneficiaries (
    id             UUID        PRIMARY KEY DEFAULT uuidv7(),
    user_id        UUID        NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name           VARCHAR(100) NOT NULL,
    account_number VARCHAR(34)  NOT NULL,
    bank_name      VARCHAR(100) NOT NULL,
    created_at     TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at     TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    -- Prevents a customer from saving the same recipient account number twice.
    CONSTRAINT idx_beneficiaries_user_account UNIQUE (user_id, account_number)
);

CREATE TABLE IF NOT EXISTS transactions (
    id                         UUID           PRIMARY KEY DEFAULT uuidv7(),
    reference_number           VARCHAR(40)    NOT NULL UNIQUE,
    sender_account_id          UUID           NOT NULL REFERENCES accounts(id) ON DELETE RESTRICT,
    beneficiary_id             UUID           REFERENCES beneficiaries(id) ON DELETE SET NULL,
    beneficiary_name           VARCHAR(100)   NOT NULL,
    beneficiary_account_number VARCHAR(34)    NOT NULL,
    amount                     NUMERIC(18, 2) NOT NULL
                               CHECK (amount > 0),
    currency                   VARCHAR(3)     NOT NULL DEFAULT 'USD',
    description                VARCHAR(255),
    status                     VARCHAR(20)    NOT NULL DEFAULT 'completed'
                               CHECK (status IN ('completed', 'flagged', 'approved')),
    reviewed_by                UUID           REFERENCES users(id) ON DELETE SET NULL,
    reviewed_at                TIMESTAMPTZ,
    created_at                 TIMESTAMPTZ    NOT NULL DEFAULT NOW(),
    updated_at                 TIMESTAMPTZ    NOT NULL DEFAULT NOW()
);

-- 2. Audit & Notification Service Tables (`audit-service`)

CREATE TABLE IF NOT EXISTS audit_logs (
    id               UUID           PRIMARY KEY DEFAULT uuidv7(),
    event_type       VARCHAR(50)    NOT NULL,
    transaction_id   UUID           NOT NULL,
    reference_number VARCHAR(40)    NOT NULL,
    actor_user_id    UUID           NOT NULL,
    amount           NUMERIC(18, 2) NOT NULL,
    currency         VARCHAR(3)     NOT NULL,
    summary          VARCHAR(255)   NOT NULL,
    created_at       TIMESTAMPTZ    NOT NULL DEFAULT NOW(),
    -- Ensures Redis Stream redeliveries do not insert duplicate audit records.
    CONSTRAINT idx_audit_tx_event UNIQUE (transaction_id, event_type)
);

CREATE TABLE IF NOT EXISTS notifications (
    id             UUID         PRIMARY KEY DEFAULT uuidv7(),
    user_id        UUID         NOT NULL,
    transaction_id UUID         NOT NULL,
    title          VARCHAR(120) NOT NULL,
    message        VARCHAR(255) NOT NULL,
    is_read        BOOLEAN      NOT NULL DEFAULT FALSE,
    created_at     TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    -- Ensures idempotent notification creation per user and transaction.
    CONSTRAINT idx_notif_user_tx UNIQUE (user_id, transaction_id)
);

-- 3. Indexes & Rationale

-- Speeds up GET /api/v1/dashboard ("last 5 transactions") and paginated
-- customer history (GET /api/v1/transactions) filtered by sender_account_id
-- and sorted newest-first without a full table scan or sort step.
CREATE INDEX IF NOT EXISTS idx_transactions_sender_created
    ON transactions (sender_account_id, created_at DESC);

-- Speeds up staff review listing (GET /api/v1/staff/transactions) when
-- filtering by status (completed / flagged / approved) ordered by created_at DESC.
CREATE INDEX IF NOT EXISTS idx_transactions_status_created
    ON transactions (status, created_at DESC);

-- Supports staff date-range filtering (from / to) and default chronological
-- sorting across all transactions when no status filter is applied.
CREATE INDEX IF NOT EXISTS idx_transactions_created_at
    ON transactions (created_at DESC);

-- Supports staff amount-range filtering (min_amount / max_amount).
CREATE INDEX IF NOT EXISTS idx_transactions_amount
    ON transactions (amount);

-- Speeds up foreign-key maintenance (ON DELETE SET NULL) when a customer
-- deletes a saved beneficiary.
CREATE INDEX IF NOT EXISTS idx_transactions_beneficiary_id
    ON transactions (beneficiary_id);

-- Speeds up paginated staff audit log queries ordered newest-first
-- (GET /api/v1/audit-logs) and lookup by reference or actor.
CREATE INDEX IF NOT EXISTS idx_audit_created_at
    ON audit_logs (created_at DESC);

CREATE INDEX IF NOT EXISTS idx_audit_logs_reference_number
    ON audit_logs (reference_number);

CREATE INDEX IF NOT EXISTS idx_audit_logs_actor_user_id
    ON audit_logs (actor_user_id);

-- Speeds up customer notification listing (GET /api/v1/notifications)
-- filtered by user_id and ordered newest-first.
CREATE INDEX IF NOT EXISTS idx_notif_user_created
    ON notifications (user_id, created_at DESC);
