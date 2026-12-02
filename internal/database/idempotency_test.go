package database

import (
	"context"
	"fmt"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/joho/godotenv"
)

func TestGenerateRequestHash(t *testing.T) {
	hash1 := generateRequestHash(1, 2, 500000)
	hash2 := generateRequestHash(1, 2, 500000)
	hash3 := generateRequestHash(1, 2, 900000)

	if hash1 != hash2 {
		t.Fatal("identical requests should produce identical hashes")
	}

	if hash1 == hash3 {
		t.Fatal("different requests should produce different hashes")
	}
}

func TestIdempotentTransfer(t *testing.T) {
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

	var balanceBefore int64
	var balanceAfter int64

	err = pool.QueryRow(ctx, `
    SELECT balance
    FROM accounts
    WHERE id = $1
`, 1).Scan(&balanceBefore)

	if err != nil {
		t.Fatalf("failed to retrieve initial balance: %v", err)
	}
	idempotentKey := fmt.Sprintf("test-%d", time.Now().UnixNano())

	//first transfer
	result1, err := IdempotentTransfer(ctx, pool, idempotentKey, 1, 2, 1000)
	if err != nil {
		t.Fatalf("first transfer failed: %v", err)
	}

	//second transfer
	result2, err := IdempotentTransfer(ctx, pool, idempotentKey, 1, 2, 1000)
	if err != nil {
		t.Fatalf("second transfer failed: %v", err)
	}

	if result1 != result2 {
		t.Errorf("expected identical results, got %+v and %+v", result1, result2)
	}

	err = pool.QueryRow(ctx, `
    SELECT balance
    FROM accounts
    WHERE id = $1
`, 1).Scan(&balanceAfter)

	if err != nil {
		t.Fatalf("failed to retrieve initial balance: %v", err)
	}

	fmt.Printf("\n Total balance before:%v and Total balance after:%v", balanceBefore, balanceAfter)

	if balanceAfter != balanceBefore-1000 {
		t.Errorf(
			"expected balance %d, got %d",
			balanceBefore-1000,
			balanceAfter,
		)
	}

}

func TestIdempotencyKeyReuseWithDifferentPayload(t *testing.T) {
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

	var balanceBefore int64
	var balanceAfter int64

	err = pool.QueryRow(ctx, `
    SELECT balance
    FROM accounts
    WHERE id = $1
`, 1).Scan(&balanceBefore)

	if err != nil {
		t.Fatalf("failed to retrieve initial balance: %v", err)
	}
	idempotentKey := fmt.Sprintf("test-%d", time.Now().UnixNano())

	//first transfer
	_, err1 := IdempotentTransfer(ctx, pool, idempotentKey, 1, 2, 1000)
	if err1 != nil {
		t.Fatalf("first transfer failed: %v", err1)
	}

	//second transfer
	_, err2 := IdempotentTransfer(ctx, pool, idempotentKey, 1, 2, 5000)

	if err2 == nil {
		t.Fatal("expected idempotency key reuse error")
	}

	if !strings.Contains(err2.Error(), "idempotency key reused with different request") {
		t.Fatalf("unexpected error: %v", err2)
	}

	err = pool.QueryRow(ctx, `
    SELECT balance
    FROM accounts
    WHERE id = $1
`, 1).Scan(&balanceAfter)

	if err != nil {
		t.Fatalf("failed to retrieve final balance: %v", err)
	}

	fmt.Printf("\n balance before:%v and balance after:%v", balanceBefore, balanceAfter)

	if balanceAfter != balanceBefore-1000 {
		t.Errorf(
			"expected balance %d, got %d",
			balanceBefore-1000,
			balanceAfter,
		)
	}
}

func TestConcurrentIdempotentTransfer(t *testing.T) {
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

	start := make(chan struct{})
	var wg sync.WaitGroup
	var balanceBefore int64
	var balanceAfter int64

	err = pool.QueryRow(ctx, `
    SELECT balance
    FROM accounts
    WHERE id = $1
`, 1).Scan(&balanceBefore)

	if err != nil {
		t.Fatalf("failed to retrieve initial balance: %v", err)
	}
	idempotentKey := fmt.Sprintf("test-%d", time.Now().UnixNano())

	var result1, result2 TransferResult

	wg.Add(2)

	go func() {
		defer wg.Done()

		<-start
		//first transfer
		result1, err = IdempotentTransfer(ctx, pool, idempotentKey, 1, 2, 1000)

		if err != nil {
			t.Errorf("first transfer failed: %v", err)
			return
		}
	}()

	go func() {
		defer wg.Done()

		<-start

		//second transfer
		result2, err = IdempotentTransfer(ctx, pool, idempotentKey, 1, 2, 1000)

		if err != nil {
			t.Errorf("second transfer failed: %v", err)
			return
		}
	}()

	close(start)
	wg.Wait()

	if result1 != result2 {
		t.Errorf("expected identical results: %+v and %+v", result1, result2)
	}

	err = pool.QueryRow(ctx, `
    SELECT balance
    FROM accounts
    WHERE id = $1
`, 1).Scan(&balanceAfter)

	if err != nil {
		t.Fatalf("failed to retrieve final balance: %v", err)
	}

	fmt.Printf("\n balance before:%v and balance after:%v", balanceBefore, balanceAfter)

	if balanceAfter != balanceBefore-1000 {
		t.Errorf(
			"expected balance %d, got %d",
			balanceBefore-1000,
			balanceAfter,
		)
	}
}

func TestIdempotentTransferRollback(t *testing.T) {}
