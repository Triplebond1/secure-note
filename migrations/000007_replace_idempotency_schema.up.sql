-- Preserve the previous transaction idempotency records.
ALTER TABLE idempotency_keys
RENAME TO idempotency_keys_legacy;

-- Preserve the old table's serial sequence.
ALTER SEQUENCE idempotency_keys_id_seq
RENAME TO idempotency_keys_legacy_id_seq;

-- Create the new schema for Secure Notes.
CREATE TABLE idempotency_keys (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    key TEXT NOT NULL,
    request_hash TEXT NOT NULL,
    response JSONB,
    status_code INT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    UNIQUE (user_id, key)
);

