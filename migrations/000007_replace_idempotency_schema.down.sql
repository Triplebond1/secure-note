DROP TABLE IF EXISTS idempotency_keys;

ALTER TABLE idempotency_keys_legacy
RENAME TO idempotency_keys;

ALTER SEQUENCE idempotency_keys_legacy_id_seq
RENAME TO idempotency_keys_id_seq;