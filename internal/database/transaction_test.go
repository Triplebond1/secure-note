package database

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/joho/godotenv"
)

// 1. Record Alice's balance before the transfer.
// 2. Call Transfer with Alice's ID (1) and a nonexistent recipient ID (e.g. 9999).
// 3. Confirm that Transfer returns an error.
// 4. Query Alice's balance again.
// 5. Confirm that her balance is unchanged.
// Your task: Write the test yourself first. Use pool.QueryRow(ctx, ...).Scan(&balance) to retrieve Alice's balance.

// Remember, we're testing that the failed transaction does not leave a partial debit.

func TestTransaction(t *testing.T) {
	if err := godotenv.Load("../../.env"); err != nil {
		t.Fatalf("failed to load .env: %v", err)

	}

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		t.Fatal("DATABASE_URL is required")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	pool, err := NewPostgresPool(ctx, databaseURL)
	if err != nil {
		t.Fatalf("failed to create postgres pool: %v", err)
	}
	defer pool.Close()

	if pool.Config().MaxConns != 10 {
		t.Fatalf("expected MaxConns to be 10, got %d", pool.Config().MaxConns)
	}

	if pool.Config().MinConns != 2 {
		t.Fatalf("expected MinConns to be 2, got %d", pool.Config().MinConns)
	}

	var balance int64
	var balanceBefore int64
	var balanceAfter int64
	fromID := 1
	toID := 99999

	//retieve user balance
	err = pool.QueryRow(ctx, `
    SELECT balance
    FROM accounts
    WHERE id = $1
`, fromID).Scan(&balance)

	fmt.Println(balance)
	balanceBefore = balance

	if err != nil {
		t.Fatalf("could not fetch Alice balance")
	}

	errr := Transfer(ctx, pool, fromID, toID, 100)

	if errr == nil {
		t.Fatalf("expected error %v", errr)
	}

	//retieve user balance
	err = pool.QueryRow(ctx, `
    SELECT balance
    FROM accounts
    WHERE id = $1
`, fromID).Scan(&balance)

	fmt.Println(balance)
	balanceAfter = balance

	if balanceBefore != balanceAfter {
		t.Fatalf("balance changed after failed transaction: before=%d, after=%d",
			balanceBefore, balanceAfter)
	}

	_, erro := pool.Exec(ctx,
		`INSERT INTO accounts (id, owner, balance)
         VALUES (1, 'Another Alice', 500000)`)

	if erro != nil {
		// wrappedErr := fmt.Errorf("failed to create account: %w", erro)

		// var pgErr *pgconn.PgError

		// if errors.As(wrappedErr, &pgErr) {
		// 	fmt.Println("SQLSTATE:", pgErr.Code)
		// 	fmt.Println("Message:", pgErr.Message)
		// 	fmt.Println("Constraint:", pgErr.ConstraintName)
		// }

		err := classifyError(erro)

		if errors.Is(err, ErrDuplicateRecord) {
			fmt.Println("duplicate record:", err)
		}
	}

	_, ero := pool.Exec(ctx, `
    INSERT INTO test_notes (user_id, content)
    VALUES (99999, 'Testing foreign key violation')
`)

	if ero != nil {
		err := classifyError(ero)

		if errors.Is(err, ErrForeignKeyViolation) {
			fmt.Println("foreign key does not exist:", err)
		}
	}

	_, erri := pool.Exec(ctx,
		`UPDATE accounts
    	SET balance = -500
    	WHERE id = 1`)

	if erri != nil {
		err := classifyError(erri)

		if errors.Is(err, ErrCheckConstraintViolation) {
			fmt.Println("check constraint violation:", err)
		}
	}

	_, err2 := pool.Exec(ctx,
		`INSERT INTO accounts (owner, balance)
VALUES (NULL, 500000)`)

	if err2 != nil {
		err := classifyError(err2)

		if errors.Is(err, ErrNotNullViolation) {
			fmt.Println("owner can ot be null:", err)
		}
	}

	// fmt.Printf("%d\n", balance)
	// fmt.Printf("%05d\n", balance)
	// fmt.Printf("%10d\n", balance)
	// fmt.Printf("%-10d\n", balance)
}
func TestConcurrentTransfers(t *testing.T) {
	if err := godotenv.Load("../../.env"); err != nil {
		t.Fatalf("failed to load .env: %v", err)

	}

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		t.Fatal("DATABASE_URL is required")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	pool, err := NewPostgresPool(ctx, databaseURL)
	if err != nil {
		t.Fatalf("failed to create postgres pool: %v", err)
	}
	defer pool.Close()

	_, err = pool.Exec(ctx, `
    UPDATE accounts
    SET balance = 1000000
    WHERE id = 1
`)
	if err != nil {
		t.Fatal(err)
	}

	_, err = pool.Exec(ctx, `
    UPDATE accounts
    SET balance = 500000
    WHERE id = 2
`)
	if err != nil {
		t.Fatal(err)
	}

	start := make(chan struct{})
	var wg sync.WaitGroup

	var totalBalanceBefore int64
	var totalBalanceAfter int64

	err = pool.QueryRow(ctx, `
		SELECT COALESCE(SUM(balance), 0) AS combined_total
		FROM accounts
		WHERE id IN (1, 2)`).Scan(&totalBalanceBefore)

	if err != nil {
		t.Fatalf("failed to retrieve initial balance: %v", err)
	}

	wg.Add(2)

	go func() {
		defer wg.Done()

		var balance1 int64
		var balance2 int64

		<-start
		err := Transfer(ctx, pool, 1, 2, 100000)
		if err != nil {
			t.Errorf("Alice to Bob transfer failed: %v", err)
			return
		}

		//retieve user balance
		err = pool.QueryRow(ctx, `
    SELECT balance
    FROM accounts
    WHERE id = $1
`, 1).Scan(&balance1)

		if err != nil {
			t.Errorf("failed to retrieve balance: %v", err)
		}

		//retieve user balance
		err = pool.QueryRow(ctx, `
    SELECT balance
    FROM accounts
    WHERE id = $1
`, 2).Scan(&balance2)

		if err != nil {
			t.Errorf("failed to retrieve balance: %v", err)
		}

		fmt.Printf("\n this is 1 transfering 100,000 to 2 the balance1:%v and balance2:%v", balance1, balance2)

	}()

	go func() {
		defer wg.Done()

		var balance1 int64
		var balance2 int64

		<-start
		err := Transfer(ctx, pool, 2, 1, 50000)
		if err != nil {
			t.Errorf("Bob to Alice transfer failed: %v", err)
			return
		}

		//retieve user balance
		err = pool.QueryRow(ctx, `
    SELECT balance
    FROM accounts
    WHERE id = $1
`, 1).Scan(&balance1)

		if err != nil {
			t.Errorf("failed to retrieve balance: %v", err)
		}

		//retieve user balance
		err = pool.QueryRow(ctx, `
    SELECT balance
    FROM accounts
    WHERE id = $1
`, 2).Scan(&balance2)

		if err != nil {
			t.Errorf("failed to retrieve balance: %v", err)
		}

		fmt.Printf("\n this is 2 transfering 50,000 back to 1 the balance1:%v and balance2:%v", balance1, balance2)

	}()

	close(start)
	wg.Wait()

	err = pool.QueryRow(ctx, `
		SELECT COALESCE(SUM(balance), 0) AS combined_total
		FROM accounts
		WHERE id IN (1, 2)`).Scan(&totalBalanceAfter)

	if err != nil {
		t.Fatalf("failed to retrieve initial balance: %v", err)
	}

	fmt.Printf("\n Total balance before:%v and Total balance after:%v", totalBalanceBefore, totalBalanceAfter)

	if totalBalanceBefore != totalBalanceAfter {
		t.Errorf("total balance before and total balance after shoulf be the the same")
	}
}
