package transfer

import (
	"context"
	"errors"
	"fmt"

	"github.com/Triplebond1/secure-notes/internal/database"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresTransferRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresTransferRepository(p *pgxpool.Pool) *PostgresTransferRepository {
	return &PostgresTransferRepository{
		pool: p,
	}
}

func (r *PostgresTransferRepository) Transfer(
	ctx context.Context,
	fromID, toID int,
	amount int64,
) error {
	// Implement using your existing database transaction logic.

	if amount <= 0 {
		return errors.New("amount must be greater than zero")
	}

	tx, err := r.pool.Begin(ctx)

	if err != nil {
		return fmt.Errorf("failed to begin transfer transaction: %w", err)
	}

	//rollback either case to ensure atomicity
	defer tx.Rollback(ctx)

	//start transaction

	if fromID == toID {
		return errors.New("sender and receiver cannot be the same account")
	}

	firstID, secondID := fromID, toID

	if firstID > secondID {
		firstID, secondID = secondID, firstID
	}

	balances := make(map[int]int64)

	for _, id := range []int{firstID, secondID} {
		var balance int64

		err := tx.QueryRow(ctx, `
        SELECT balance
        FROM accounts
        WHERE id = $1
        FOR UPDATE
    `, id).Scan(&balance)

		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return database.ErrAccountNotFound
			}

			return fmt.Errorf("failed to retrieve account balance: %w", err)
		}

		balances[id] = balance
	}

	balance := balances[fromID]

	//check if balance is not less than amount
	if balance < amount {
		return database.ErrInsufficientFunds
	}

	//deduct user A account
	_, err = tx.Exec(ctx, `
    UPDATE accounts
    SET balance = balance - $1
    WHERE id = $2
`, amount, fromID)

	if err != nil {
		return database.ClassifyError(fmt.Errorf("failed to debit sender: %w", err))
	}

	//credit user B account
	tag, err := tx.Exec(ctx, `
    UPDATE accounts
    SET balance = balance + $1
    WHERE id = $2
`, amount, toID)

	if err != nil {
		return database.ClassifyError(fmt.Errorf("failed to credit receiver: %w", err))
	}

	if tag.RowsAffected() != 1 {
		return database.ErrAccountNotFound
	}

	//commit the transaction

	return tx.Commit(ctx)
}
