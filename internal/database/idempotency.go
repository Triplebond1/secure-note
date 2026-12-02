package database

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

type TransferResult struct {
	FromID int
	ToID   int
	Amount int64
	Status string
}

func IdempotentTransfer(
	ctx context.Context,
	pool *pgxpool.Pool,
	idempotencyKey string,
	fromID, toID int,
	amount int64,
) (TransferResult, error) {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return TransferResult{}, err
	}
	defer tx.Rollback(ctx)

	requestHash := generateRequestHash(fromID, toID, amount)

	tag, err := tx.Exec(ctx, `
    INSERT INTO idempotency_keys (
        idempotency_key,
        request_hash,
        status
    )
    VALUES ($1, $2, 'processing')
    ON CONFLICT (idempotency_key) DO NOTHING
`, idempotencyKey, requestHash)

	if err != nil {
		return TransferResult{}, err
	}

	if tag.RowsAffected() == 0 {
		// The key already exists.
		// We must inspect the existing record.
		var storedHash string
		var status string
		var response []byte

		err = tx.QueryRow(ctx, `
    SELECT request_hash, status, response
    FROM idempotency_keys
    WHERE idempotency_key = $1
`, idempotencyKey).Scan(
			&storedHash,
			&status,
			&response,
		)

		if err != nil {
			return TransferResult{}, err
		}

		if storedHash != requestHash {
			return TransferResult{}, errors.New("idempotency key reused with different request")
		}

		switch status {
		case "completed":
			var result TransferResult

			if err := json.Unmarshal(response, &result); err != nil {
				return TransferResult{}, err
			}

			return result, nil

		case "processing":
			// Handle an unexpected or incomplete state.

			return TransferResult{}, errors.New("unexpected processing state")

		default:
			// Handle an unknown status.

			return TransferResult{}, fmt.Errorf("unknown idempotency status: %s", status)
		}
	}

	if err := transferWithinTx(ctx, tx, fromID, toID, amount); err != nil {
		return TransferResult{}, fmt.Errorf("unable to finish transfer: %w", err)
	}

	result := TransferResult{
		FromID: fromID,
		ToID:   toID,
		Amount: amount,
		Status: "completed",
	}

	response, err := json.Marshal(result)
	if err != nil {
		return TransferResult{}, fmt.Errorf("failed to serialize transfer result: %w", err)
	}

	tagX, err := tx.Exec(ctx, `
		UPDATE idempotency_keys
SET status = 'completed',
    response = $1
WHERE idempotency_key = $2`,
		response, idempotencyKey,
	)
	if err != nil {
		return TransferResult{}, fmt.Errorf("failed to update idempotency key: %w", err)
	}

	if tagX.RowsAffected() != 1 {
		return TransferResult{}, errors.New("idempotency key update affected no rows")
	}

	if err := tx.Commit(ctx); err != nil {
		return TransferResult{}, fmt.Errorf("failed to commit idempotent transfer: %w", err)
	}

	return result, nil

}

func generateRequestHash(fromID, toID int, amount int64) string {
	data := fmt.Sprintf("%d:%d:%d", fromID, toID, amount)

	hash := sha256.Sum256([]byte(data))

	return hex.EncodeToString(hash[:])
}
