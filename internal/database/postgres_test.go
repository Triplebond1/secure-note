package database

import (
	"context"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

func TestNewPostgresPool(t *testing.T) {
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

	stats := pool.Stat()

	fmt.Println("Total connections:", stats.TotalConns())
	fmt.Println("Idle connections:", stats.IdleConns())
	fmt.Println("Acquired connections:", stats.AcquiredConns())

	conn, err := pool.Acquire(ctx)
	if err != nil {
		t.Fatal(err)
	}

	fmt.Println("After acquire:", pool.Stat().AcquiredConns())

	conn.Release()

	fmt.Println("After release:", pool.Stat().AcquiredConns())

	conns := make([]*pgxpool.Conn, 0, 10)

	for i := 0; i < 10; i++ {
		conn, err := pool.Acquire(ctx)
		if err != nil {
			t.Fatalf("failed to acquire connection %d: %v", i+1, err)
		}

		conns = append(conns, conn)
	}

	defer func() {
		for _, conn := range conns {
			conn.Release()
		}
	}()

	if pool.Stat().AcquiredConns() != 10 {
		t.Fatalf("expected 10 acquired connections, got %d",
			pool.Stat().AcquiredConns())
	}

	waitCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	_, er := pool.Acquire(waitCtx)

	if er == nil {
		t.Fatal("expected acquisition to time out, but got a connection")
	}

	if !errors.Is(er, context.DeadlineExceeded) {
		t.Fatalf("expected context deadline exceeded, got: %v", er)
	}

	fmt.Println("Empty acquire count:", stats.EmptyAcquireCount())
	fmt.Println("Acquire duration:", stats.AcquireDuration())
	fmt.Println("Canceled acquire count:", stats.CanceledAcquireCount())

	fmt.Println("Acquired:", pool.Stat().AcquiredConns())

	if pool == nil {
		t.Fatal("expected a database pool, got nil")
	}
}

func processOne(ctx context.Context, pool *pgxpool.Pool) error {
	conn, err := pool.Acquire(ctx)
	if err != nil {
		return err
	}
	defer conn.Release()

	// Simulate database work
	fmt.Println("Processing with connection")

	return nil
}

func processMany(ctx context.Context, pool *pgxpool.Pool) error {
	for i := 0; i < 10; i++ {
		if err := processOne(ctx, pool); err != nil {
			return err
		}
	}

	return nil
}

func TestProcessManyContext(t *testing.T) {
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

	stats := pool.Stat()

	fmt.Println("Total connections:", stats.TotalConns())
	fmt.Println("Idle connections:", stats.IdleConns())
	fmt.Println("Acquired connections:", stats.AcquiredConns())

	erro := processMany(ctx, pool)
	if erro != nil {
		t.Fatalf("processMany failed: %v", erro)
	}

	fmt.Println("Acquired:", pool.Stat().AcquiredConns())
}
