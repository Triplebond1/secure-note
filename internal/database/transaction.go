package database

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func Transfer(ctx context.Context, pool *pgxpool.Pool, fromID int, toID int, amount int64) error {

	tx, err := pool.Begin(ctx)

	if err != nil {
		return fmt.Errorf("failed to begin transfer transaction: %w", err)
	}

	//rollback either case to ensure atomicity
	defer tx.Rollback(ctx)

	if err := transferWithinTx(ctx, tx, fromID, toID, amount); err != nil {
		return err
	}

	//commit the transaction

	return tx.Commit(ctx)
}

func transferWithinTx(
	ctx context.Context,
	tx pgx.Tx,
	fromID, toID int,
	amount int64,
) error {

	if amount <= 0 {
		return errors.New("amount must be greater than zero")
	}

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
				return ErrAccountNotFound
			}

			return fmt.Errorf("failed to retrieve account balance: %w", err)
		}

		balances[id] = balance
	}

	balance := balances[fromID]

	//check if balance is not less than amount
	if balance < amount {
		return ErrInsufficientFunds
	}

	//deduct user A account
	_, err := tx.Exec(ctx, `
    UPDATE accounts
    SET balance = balance - $1
    WHERE id = $2
`, amount, fromID)

	if err != nil {
		return classifyError(fmt.Errorf("failed to debit sender: %w", err))
	}

	//credit user B account
	tag, err := tx.Exec(ctx, `
    UPDATE accounts
    SET balance = balance + $1
    WHERE id = $2
`, amount, toID)

	if err != nil {
		return classifyError(fmt.Errorf("failed to credit receiver: %w", err))
	}

	if tag.RowsAffected() != 1 {
		return ErrAccountNotFound
	}
	return nil
}
