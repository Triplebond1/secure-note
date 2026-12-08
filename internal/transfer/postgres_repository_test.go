package transfer

import (
	"context"
	"fmt"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/Triplebond1/secure-notes/internal/database"
	"github.com/joho/godotenv"
)

func TestPostgresTransferRepository_Transfer(t *testing.T) {
	// Test implementation
	if err := godotenv.Load("../../.env"); err != nil {
		t.Fatalf("failed to load .env: %v", err)

	}

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		t.Fatal("DATABASE_URL is required")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)

	defer cancel()

	pool, err := database.NewPostgresPool(ctx, databaseURL)

	if err != nil {
		t.Fatalf("failed to create postgres pool: %v", err)
	}

	if pool.Config().MaxConns != 10 {
		t.Fatalf("expected MaxConns to be 10, got %d", pool.Config().MaxConns)
	}

	if pool.Config().MinConns != 2 {
		t.Fatalf("expected MinConns to be 2, got %d", pool.Config().MinConns)
	}

	defer pool.Close()

	var balance int64
	var balanceBefore int64
	var balanceAfter int64
	var balanceBefore2 int64
	var balanceAfter2 int64
	fromID := 1
	toID := 2

	//retieve user1 balance
	err = pool.QueryRow(ctx, `
    SELECT balance
    FROM accounts
    WHERE id = $1
`, fromID).Scan(&balance)

	if err != nil {
		t.Fatalf("could not fetch Alice balance")
	}

	fmt.Println(balance)

	balanceBefore = balance

	//retieve user2 balance
	err = pool.QueryRow(ctx, `
    SELECT balance
    FROM accounts
    WHERE id = $1
`, toID).Scan(&balance)

	if err != nil {
		t.Fatalf("could not fetch Alice balance")
	}

	fmt.Println(balance)

	balanceBefore2 = balance

	repo := NewPostgresTransferRepository(pool)

	err = repo.Transfer(ctx, fromID, toID, 1000)

	if err != nil {
		t.Fatalf("failed to create postgres pool: %v", err)
	}

	//retieve user1 balance
	err = pool.QueryRow(ctx, `
    SELECT balance
    FROM accounts
    WHERE id = $1
`, fromID).Scan(&balance)

	if err != nil {
		t.Fatalf("could not fetch Alice balance")
	}

	fmt.Println(balance)
	balanceAfter = balance

	//retieve user2 balance
	err = pool.QueryRow(ctx, `
    SELECT balance
    FROM accounts
    WHERE id = $1
`, toID).Scan(&balance)

	if err != nil {
		t.Fatalf("could not fetch Alice balance")
	}

	fmt.Println(balance)

	balanceAfter2 = balance

	if balanceAfter != balanceBefore-1000 || balanceAfter2 != balanceBefore2+1000 {
		t.Fatalf("incorrect balance in transaction: before1=%d, after1=%d, before2=%d, after2=%d",
			balanceBefore, balanceAfter, balanceBefore2, balanceAfter2)
	}

}

func TestPostgresTransferRepository_TransferFailed(t *testing.T) {
	// Test implementation
	if err := godotenv.Load("../../.env"); err != nil {
		t.Fatalf("failed to load .env: %v", err)

	}

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		t.Fatal("DATABASE_URL is required")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)

	defer cancel()

	pool, err := database.NewPostgresPool(ctx, databaseURL)

	if err != nil {
		t.Fatalf("failed to create postgres pool: %v", err)
	}

	if pool.Config().MaxConns != 10 {
		t.Fatalf("expected MaxConns to be 10, got %d", pool.Config().MaxConns)
	}

	if pool.Config().MinConns != 2 {
		t.Fatalf("expected MinConns to be 2, got %d", pool.Config().MinConns)
	}

	t.Cleanup(func() {
		pool.Close()
	})

	var balance int64
	var balanceBefore int64
	var balanceAfter int64
	var balanceBefore2 int64
	var balanceAfter2 int64
	var fromID int
	var toID int

	err = pool.QueryRow(ctx, `
    INSERT INTO accounts (owner, balance)
    VALUES ($1, $2)
    RETURNING id
`, "Test Alice", 500000).Scan(&fromID)

	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		_, err := pool.Exec(
			context.Background(),
			`DELETE FROM accounts WHERE id IN ($1, $2)`,
			fromID, toID,
		)

		if err != nil {
			t.Errorf("failed to clean up test account: %v", err)
		}

	})

	err = pool.QueryRow(ctx, `
    INSERT INTO accounts (owner, balance)
    VALUES ($1, $2)
    RETURNING id
`, "Test Bob", 300000).Scan(&toID)

	if err != nil {
		t.Fatal(err)
	}

	//retieve user1 balance
	err = pool.QueryRow(ctx, `
    SELECT balance
    FROM accounts
    WHERE id = $1
`, fromID).Scan(&balance)

	if err != nil {
		t.Fatalf("could not fetch Alice balance")
	}

	fmt.Println(balance)

	balanceBefore = balance

	//retieve user2 balance
	err = pool.QueryRow(ctx, `
    SELECT balance
    FROM accounts
    WHERE id = $1
`, toID).Scan(&balance)

	if err != nil {
		t.Fatalf("could not fetch Alice balance")
	}

	fmt.Println(balance)

	balanceBefore2 = balance

	repo := NewPostgresTransferRepository(pool)

	err = repo.Transfer(ctx, fromID, toID, 1000)

	if err != nil {
		t.Fatalf("the transfer should fail: %v", err)
	}
	t.Logf("transfer failed as expected: %v", err)

	//retieve user1 balance
	err = pool.QueryRow(ctx, `
    SELECT balance
    FROM accounts
    WHERE id = $1
`, fromID).Scan(&balance)

	if err != nil {
		t.Fatalf("could not fetch Alice balance")
	}

	fmt.Println(balance)
	balanceAfter = balance

	//retieve user2 balance
	err = pool.QueryRow(ctx, `
    SELECT balance
    FROM accounts
    WHERE id = $1
`, toID).Scan(&balance)

	if err != nil {
		t.Fatalf("could not fetch Alice balance")
	}

	fmt.Println(balance)

	balanceAfter2 = balance

	if balanceAfter != balanceBefore-1000 || balanceAfter2 != balanceBefore2+1000 {
		t.Fatalf(
			"balances changed unexpectedly: before1=%d, after1=%d, before2=%d, after2=%d",
			balanceBefore, balanceAfter, balanceBefore2, balanceAfter2,
		)
	}

}

func TestConcurrentPostgresTransferRepository(t *testing.T) {
	if err := godotenv.Load("../../.env"); err != nil {
		t.Fatalf("failed to load .env: %v", err)

	}

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		t.Fatal("DATABASE_URL is required")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pool, err := database.NewPostgresPool(ctx, databaseURL)

	if err != nil {
		t.Fatalf("failed to create postgres pool: %v", err)
	}

	if pool.Config().MaxConns != 10 {
		t.Fatalf("expected MaxConns to be 10, got %d", pool.Config().MaxConns)
	}

	if pool.Config().MinConns != 2 {
		t.Fatalf("expected MinConns to be 2, got %d", pool.Config().MinConns)
	}

	t.Cleanup(func() {
		pool.Close()
	})

	var fromID int
	var toID int
	err = pool.QueryRow(ctx, `
    INSERT INTO accounts (owner, balance)
    VALUES ($1, $2)
    RETURNING id
`, "Test Alice", 500000).Scan(&fromID)

	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		_, err := pool.Exec(
			context.Background(),
			`DELETE FROM accounts WHERE id IN ($1, $2)`,
			fromID, toID,
		)

		if err != nil {
			t.Errorf("failed to clean up test account: %v", err)
		}

	})

	err = pool.QueryRow(ctx, `
    INSERT INTO accounts (owner, balance)
    VALUES ($1, $2)
    RETURNING id
`, "Test Bob", 300000).Scan(&toID)

	if err != nil {
		t.Fatal(err)
	}

	repo := NewPostgresTransferRepository(pool)

	start := make(chan struct{})
	var wg sync.WaitGroup

	var totalBalanceBefore int64
	var totalBalanceAfter int64

	err = pool.QueryRow(ctx, `
    SELECT COALESCE(SUM(balance), 0)
    FROM accounts
    WHERE id IN ($1, $2)
`, fromID, toID).Scan(&totalBalanceBefore)

	if err != nil {
		t.Fatalf("failed to retrieve initial balance: %v", err)
	}

	wg.Add(2)

	go func() {
		defer wg.Done()

		var balance1 int64
		var balance2 int64

		<-start
		err := repo.Transfer(ctx, fromID, toID, 100000)
		if err != nil {
			t.Errorf("Alice to Bob transfer failed: %v", err)
			return
		}

		//retieve user balance
		err = pool.QueryRow(ctx, `
    SELECT balance
    FROM accounts
    WHERE id = $1
`, fromID).Scan(&balance1)

		if err != nil {
			t.Errorf("failed to retrieve balance: %v", err)
		}

		//retieve user balance
		err = pool.QueryRow(ctx, `
    SELECT balance
    FROM accounts
    WHERE id = $1
`, toID).Scan(&balance2)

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
		err := repo.Transfer(ctx, toID, fromID, 50000)
		if err != nil {
			t.Errorf("Bob to Alice transfer failed: %v", err)
			return
		}

		//retieve user balance
		err = pool.QueryRow(ctx, `
    SELECT balance
    FROM accounts
    WHERE id = $1
`, fromID).Scan(&balance1)

		if err != nil {
			t.Errorf("failed to retrieve balance: %v", err)
		}

		//retieve user balance
		err = pool.QueryRow(ctx, `
    SELECT balance
    FROM accounts
    WHERE id = $1
`, toID).Scan(&balance2)

		if err != nil {
			t.Errorf("failed to retrieve balance: %v", err)
		}

		fmt.Printf("\n this is 2 transfering 50,000 back to 1 the balance1:%v and balance2:%v", balance1, balance2)

	}()

	close(start)
	wg.Wait()

	err = pool.QueryRow(ctx, `
    SELECT COALESCE(SUM(balance), 0)
    FROM accounts
    WHERE id IN ($1, $2)
`, fromID, toID).Scan(&totalBalanceAfter)

	if err != nil {
		t.Fatalf("failed to retrieve initial balance: %v", err)
	}

	fmt.Printf("\n Total balance before:%v and Total balance after:%v", totalBalanceBefore, totalBalanceAfter)

	if totalBalanceBefore != totalBalanceAfter {
		t.Errorf("total balance changed: before=%d, after=%d",
			totalBalanceBefore, totalBalanceAfter)
	}
}
