package auth

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func DatabaseConnection(t *testing.T) (*pgxpool.Pool, int64, string, error) {
	databaseURL := os.Getenv("DATABASE_URL_TEST")
	if databaseURL == "" {
		t.Fatal("DATABASE_URL_TEST is not set")
	}

	pool, err := pgxpool.New(context.Background(), databaseURL)
	if err != nil {
		t.Fatalf("failed to create connection pool: %v", err)
	}

	if err := pool.Ping(context.Background()); err != nil {
		t.Fatalf("failed to ping database: %v", err)
	}

	var userID int64

	err = pool.QueryRow(
		context.Background(),
		`INSERT INTO users (email, password_hash)
	 VALUES ($1, $2)
	 RETURNING id`,
		"refresh-test@example.com",
		"test-hash",
	).Scan(&userID)

	if err != nil {
		t.Fatalf("failed to create test user: %v", err)
	}

	token, err := GenerateRefreshToken()
	if err != nil {
		t.Fatalf("failed to generate refresh token: %v", err)
	}

	tokenHash := HashRefreshToken(token)
	return pool, userID, tokenHash, nil
}

func CreateTestRefreshToken(t *testing.T, pool *pgxpool.Pool, userID int64, tokenHash string) (sessionId int64, tokenId int64, er error) {
	var sessionID int64

	err := pool.QueryRow(
		context.Background(),
		`INSERT INTO sessions (user_id, expires_at)
     VALUES ($1, NOW() + INTERVAL '30 days')
     RETURNING id`,
		userID,
	).Scan(&sessionID)

	if err != nil {
		t.Fatalf("failed to create test session: %v", err)
	}

	var tokenID int64

	err = pool.QueryRow(
		context.Background(),
		`INSERT INTO refresh_tokens (session_id, token_hash, expires_at)
     VALUES ($1, $2, NOW() + INTERVAL '30 days')
     RETURNING id`,
		sessionID,
		tokenHash,
	).Scan(&tokenID)

	if err != nil {
		t.Fatalf("failed to create refresh token: %v", err)
	}

	return sessionID, tokenID, nil
}

func CreateTestSession(t *testing.T, pool *pgxpool.Pool, userID int64) int64 {
	var sessionID int64

	err := pool.QueryRow(
		context.Background(),
		`INSERT INTO sessions (user_id, expires_at)
         VALUES ($1, NOW() + INTERVAL '30 days')
         RETURNING id`,
		userID,
	).Scan(&sessionID)

	if err != nil {
		t.Fatalf("failed to create test session: %v", err)
	}

	return sessionID
}

func CreateTestToken(
	t *testing.T,
	pool *pgxpool.Pool,
	sessionID int64,
	tokenHash string,
) int64 {
	var tokenID int64

	err := pool.QueryRow(
		context.Background(),
		`INSERT INTO refresh_tokens (session_id, token_hash, expires_at)
         VALUES ($1, $2, NOW() + INTERVAL '30 days')
         RETURNING id`,
		sessionID,
		tokenHash,
	).Scan(&tokenID)

	if err != nil {
		t.Fatalf("failed to create test refresh token: %v", err)
	}

	return tokenID
}

func TestValidateRefreshTokenRepository(t *testing.T) {
	pool, userID, tokenHash, err := DatabaseConnection(t)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		_, err := pool.Exec(
			context.Background(),
			`DELETE FROM users WHERE id = $1`,
			userID,
		)
		if err != nil {
			t.Errorf("failed to clean up test user: %v", err)
		}

		pool.Close()
	})

	sessionID, tokenID, err := CreateTestRefreshToken(t, pool, userID, tokenHash)
	if err != nil {
		t.Fatal(err)
	}

	tx, err := pool.Begin(context.Background())
	if err != nil {
		t.Fatalf("failed to begin transaction: %v", err)
	}
	defer tx.Rollback(context.Background())

	repo := NewPostgresRefreshTokenRepository(pool)

	record, err := repo.GetByHashForUpdate(
		context.Background(),
		tx,
		tokenHash,
	)
	if err != nil {
		t.Fatalf("failed to get refresh token: %v", err)
	}
	if record.ID != tokenID {
		t.Fatalf("expected token ID %d, got %d", tokenID, record.ID)
	}

	if record.SessionID != sessionID {
		t.Fatalf("expected session ID %d, got %d", sessionID, record.SessionID)
	}

	if record.TokenHash != tokenHash {
		t.Fatal("token hash does not match")
	}

	_, err = repo.GetByHashForUpdate(
		context.Background(),
		tx,
		"nonexistent-token-hash",
	)

	if !errors.Is(err, ErrRefreshTokenNotFound) {
		t.Fatalf("expected ErrRefreshTokenNotFound, got %v", err)
	}

}

func TestRefreshTokenAtomicity(t *testing.T) {
	pool, userID, tokenHash, err := DatabaseConnection(t)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		_, err := pool.Exec(
			context.Background(),
			`DELETE FROM users WHERE id = $1`,
			userID,
		)
		if err != nil {
			t.Errorf("failed to clean up test user: %v", err)
		}

		pool.Close()
	})

	_, _, err = CreateTestRefreshToken(t, pool, userID, tokenHash)
	if err != nil {
		t.Fatal(err)
	}

	txA, err := pool.Begin(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer txA.Rollback(context.Background())

	repo := NewPostgresRefreshTokenRepository(pool)

	_, err = repo.GetByHashForUpdate(
		context.Background(),
		txA,
		tokenHash,
	)
	if err != nil {
		t.Fatal(err)
	}

	txB, err := pool.Begin(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer txB.Rollback(context.Background())

	locked := make(chan error, 1)

	go func() {
		_, err := repo.GetByHashForUpdate(
			context.Background(),
			txB,
			tokenHash,
		)
		locked <- err
	}()

	select {
	case err := <-locked:
		t.Fatalf("expected transaction B to wait, but it returned: %v", err)

	case <-time.After(500 * time.Millisecond):
		t.Log("Transaction B is still waiting for transaction A")
	}

	if err := txA.Commit(context.Background()); err != nil {
		t.Fatalf("failed to commit transaction A: %v", err)
	}

	select {
	case err := <-locked:
		if err != nil {
			t.Fatalf("transaction B failed to acquire lock: %v", err)
		}
		t.Log("Transaction B acquired the lock after A committed")

	case <-time.After(5 * time.Second):
		t.Fatal("transaction B did not acquire the lock in time")
	}
}

func TestConcurrentRefreshTokenAccess(t *testing.T) {
	pool, userID, tokenHash, err := DatabaseConnection(t)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		_, err := pool.Exec(
			context.Background(),
			`DELETE FROM users WHERE id = $1`,
			userID,
		)
		if err != nil {
			t.Errorf("failed to clean up test user: %v", err)
		}

		pool.Close()
	})

	_, tokenID, err := CreateTestRefreshToken(t, pool, userID, tokenHash)
	if err != nil {
		t.Fatal(err)
	}

	repo := NewPostgresRefreshTokenRepository(pool)

	// Transaction A acquires the row lock.
	txA, err := pool.Begin(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer txA.Rollback(context.Background())

	_, err = repo.GetByHashForUpdate(
		context.Background(),
		txA,
		tokenHash,
	)
	if err != nil {
		t.Fatal(err)
	}

	// Transaction A marks the token as used.
	// _, err = txA.Exec(
	// 	context.Background(),
	// 	`UPDATE refresh_tokens
	// 	 SET used_at = NOW()
	// 	 WHERE id = $1`,
	// 	tokenID,
	// )
	// if err != nil {
	// 	t.Fatalf("failed to mark token as used: %v", err)
	// }

	tag, err := txA.Exec(
		context.Background(),
		`UPDATE refresh_tokens
     SET used_at = NOW()
     WHERE id = $1`,
		tokenID,
	)
	if err != nil {
		t.Fatal(err)
	}

	if tag.RowsAffected() != 1 {
		t.Fatalf("expected 1 updated row, got %d", tag.RowsAffected())
	}

	// Transaction B starts while A still holds the lock.
	txB, err := pool.Begin(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer txB.Rollback(context.Background())

	var isolation string

	err = txB.QueryRow(
		context.Background(),
		`SHOW transaction_isolation`,
	).Scan(&isolation)

	if err != nil {
		t.Fatal(err)
	}

	t.Logf("Transaction B isolation level: %s", isolation)

	type lockResult struct {
		record *RefreshTokenRecord
		err    error
	}

	locked := make(chan lockResult, 1)

	go func() {
		record, err := repo.GetByHashForUpdate(
			context.Background(),
			txB,
			tokenHash,
		)

		locked <- lockResult{
			record: record,
			err:    err,
		}
	}()

	// Verify that B is waiting.
	select {
	case result := <-locked:
		t.Fatalf(
			"expected transaction B to wait, but it returned: %v",
			result.err,
		)

	case <-time.After(500 * time.Millisecond):
		t.Log("Transaction B is still waiting for transaction A")
	}

	// A commits and releases its lock.
	if err := txA.Commit(context.Background()); err != nil {
		t.Fatalf("failed to commit transaction A: %v", err)
	}

	// B should now acquire the lock and observe A's committed update.
	select {
	case result := <-locked:
		if result.err != nil {
			t.Fatalf("transaction B failed: %v", result.err)
		}

		if result.record.UsedAt == nil {
			t.Fatal("expected transaction B to observe used token")
		}

		t.Logf("Transaction B UsedAt: %v", result.record.UsedAt)

		t.Log("Transaction B correctly observed the token as used")

	case <-time.After(5 * time.Second):
		t.Fatal("transaction B did not acquire the lock in time")
	}
}

func TestRefreshTokenReuseRevokesSession(t *testing.T) {
	pool, userID, tokenHash, err := DatabaseConnection(t)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		_, err := pool.Exec(
			context.Background(),
			`DELETE FROM users WHERE id = $1`,
			userID,
		)
		if err != nil {
			t.Errorf("failed to clean up test user: %v", err)
		}

		pool.Close()
	})

	sessionID := CreateTestSession(t, pool, userID)
	if sessionID == 0 {
		t.Fatal("failed to create test session")
	}

	token, err := GenerateRefreshToken()
	if err != nil {
		t.Fatalf("failed to generate refresh token: %v", err)
	}

	tokenHash2 := HashRefreshToken(token)

	tokenID1 := CreateTestToken(t, pool, sessionID, tokenHash)
	if tokenID1 == 0 {
		t.Fatal("failed to create test refresh token")
	}

	tokenID2 := CreateTestToken(t, pool, sessionID, tokenHash2)
	if tokenID2 == 0 {
		t.Fatal("failed to create test refresh token")
	}

	repo := NewPostgresRefreshTokenRepository(pool)

	_, err = pool.Exec(
		context.Background(),
		`UPDATE refresh_tokens
         SET used_at =  NOW()
         WHERE id = $1`,
		tokenID1,
	)

	if err != nil {
		t.Errorf("failed to revoke refresh token: %v", err)
	}

	_, err = repo.Rotate(context.Background(), tokenHash, "replacement-hash")

	if !errors.Is(err, ErrRefreshTokenReused) {
		t.Fatalf("expected ErrRefreshTokenReused, got %v", err)
	}

	var sessionRevokedAt *time.Time

	err = pool.QueryRow(
		context.Background(),
		`SELECT revoked_at FROM sessions WHERE id = $1`,
		sessionID,
	).Scan(&sessionRevokedAt)

	if err != nil {
		t.Fatal(err)
	}

	if sessionRevokedAt == nil {
		t.Fatal("expected session to be revoked")
	}

	var revokedCount int

	err = pool.QueryRow(
		context.Background(),
		`SELECT COUNT(*)
     FROM refresh_tokens
     WHERE session_id = $1
       AND revoked_at IS NOT NULL`,
		sessionID,
	).Scan(&revokedCount)

	if err != nil {
		t.Fatal(err)
	}

	if revokedCount != 2 {
		t.Fatalf("expected 2 revoked tokens, got %d", revokedCount)
	}

	sessionID2 := CreateTestSession(t, pool, userID)
	if sessionID2 == 0 {
		t.Fatal("failed to create test session")
	}

	token2, err := GenerateRefreshToken()
	if err != nil {
		t.Fatalf("failed to generate refresh token: %v", err)
	}

	tokenHash3 := HashRefreshToken(token2)

	tokenID3 := CreateTestToken(t, pool, sessionID2, tokenHash3)
	if tokenID3 == 0 {
		t.Fatal("failed to create test refresh token")
	}

	var session2RevokedAt *time.Time

	err = pool.QueryRow(
		context.Background(),
		`SELECT revoked_at FROM sessions WHERE id = $1`,
		sessionID2,
	).Scan(&session2RevokedAt)

	if err != nil {
		t.Fatal(err)
	}

	if session2RevokedAt != nil {
		t.Fatal("second session should remain active")
	}

	var revokedCount2 int

	err = pool.QueryRow(
		context.Background(),
		`SELECT COUNT(*)
     FROM refresh_tokens
     WHERE id = $1
       AND revoked_at IS NOT NULL`,
		tokenID3,
	).Scan(&revokedCount2)

	if err != nil {
		t.Fatal(err)
	}

	if revokedCount2 != 0 {
		t.Fatal("second token should remain active")
	}
}

func TestExpiredRefreshToken(t *testing.T) {
	pool, userID, _, err := DatabaseConnection(t)

	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		_, err := pool.Exec(
			context.Background(),
			`DELETE FROM users WHERE id = $1`,
			userID,
		)

		if err != nil {
			t.Errorf("failed to clean up test user: %v", err)
		}

		pool.Close()
	})

	sessionID := CreateTestSession(t, pool, userID)
	if sessionID == 0 {
		t.Fatal("failed to create test session")
	}

	token, err := GenerateRefreshToken()
	if err != nil {
		t.Fatalf("failed to generate refresh token: %v", err)
	}

	tokenHash := HashRefreshToken(token)

	tokenID := CreateTestToken(t, pool, sessionID, tokenHash)
	if tokenID == 0 {
		t.Fatal("failed to create test refresh token")
	}

	_, err = pool.Exec(
		context.Background(),
		`UPDATE refresh_tokens
         SET expires_at = NOW() - INTERVAL '1 hour'
         WHERE id = $1`,
		tokenID,
	)

	if err != nil {
		t.Fatalf("failed to expire refresh token: %v", err)
	}

	repo := NewPostgresRefreshTokenRepository(pool)

	_, err = repo.Rotate(
		context.Background(),
		tokenHash,
		"replacement-hash",
	)

	if !errors.Is(err, ErrRefreshTokenExpired) {
		t.Fatalf("expected ErrRefreshTokenExpired, got %v", err)
	}

	var tokenCount int

	err = pool.QueryRow(
		context.Background(),
		`SELECT COUNT(*)
     FROM refresh_tokens
     WHERE session_id = $1`,
		sessionID,
	).Scan(&tokenCount)

	if err != nil {
		t.Fatal(err)
	}

	if tokenCount != 1 {
		t.Fatalf("expected 1 token, got %d", tokenCount)
	}
}

func TestExpiredSession(t *testing.T) {
	pool, userID, _, err := DatabaseConnection(t)

	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		_, err := pool.Exec(
			context.Background(),
			`DELETE FROM users WHERE id = $1`,
			userID,
		)

		if err != nil {
			t.Errorf("failed to clean up test user: %v", err)
		}

		pool.Close()
	})

	sessionID := CreateTestSession(t, pool, userID)
	if sessionID == 0 {
		t.Fatal("failed to create test session")
	}

	token, err := GenerateRefreshToken()
	if err != nil {
		t.Fatalf("failed to generate refresh token: %v", err)
	}

	tokenHash := HashRefreshToken(token)

	tokenID := CreateTestToken(t, pool, sessionID, tokenHash)
	if tokenID == 0 {
		t.Fatal("failed to create test refresh token")
	}

	_, err = pool.Exec(
		context.Background(),
		`UPDATE sessions
     	SET expires_at = NOW() - INTERVAL '1 hour'
     	WHERE id = $1`,
		sessionID,
	)

	if err != nil {
		t.Fatalf("failed to expire session: %v", err)
	}

	repo := NewPostgresRefreshTokenRepository(pool)

	_, err = repo.Rotate(
		context.Background(),
		tokenHash,
		"replacement-hash",
	)

	if !errors.Is(err, ErrSessionExpired) {
		t.Fatalf("expected ErrSessionExpired, got %v", err)
	}

	var revokedAt *time.Time

	err = pool.QueryRow(
		context.Background(),
		`SELECT revoked_at FROM sessions WHERE id = $1`,
		sessionID,
	).Scan(&revokedAt)

	if err != nil {
		t.Fatal(err)
	}

	if revokedAt != nil {
		t.Fatal("expired session should not be marked as revoked")
	}

}

func TestRevokedSession(t *testing.T) {
	pool, userID, _, err := DatabaseConnection(t)

	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		_, err := pool.Exec(
			context.Background(),
			`DELETE FROM users WHERE id = $1`,
			userID,
		)

		if err != nil {
			t.Errorf("failed to clean up test user: %v", err)
		}

		pool.Close()
	})

	sessionID := CreateTestSession(t, pool, userID)
	if sessionID == 0 {
		t.Fatal("failed to create test session")
	}

	token, err := GenerateRefreshToken()
	if err != nil {
		t.Fatalf("failed to generate refresh token: %v", err)
	}

	tokenHash := HashRefreshToken(token)

	tokenID := CreateTestToken(t, pool, sessionID, tokenHash)
	if tokenID == 0 {
		t.Fatal("failed to create test refresh token")
	}

	_, err = pool.Exec(
		context.Background(),
		`UPDATE sessions
		SET revoked_at = NOW()
		WHERE id = $1`,
		sessionID,
	)

	if err != nil {
		t.Fatalf("failed to revoke session: %v", err)
	}

	repo := NewPostgresRefreshTokenRepository(pool)

	_, err = repo.Rotate(
		context.Background(),
		tokenHash,
		"replacement-hash",
	)

	if !errors.Is(err, ErrSessionRevoked) {
		t.Fatalf("expected ErrSessionRevoked, got %v", err)
	}

	var revokedAt *time.Time

	err = pool.QueryRow(
		context.Background(),
		`SELECT revoked_at FROM sessions WHERE id = $1`,
		sessionID,
	).Scan(&revokedAt)

	if err != nil {
		t.Fatal(err)
	}

	if revokedAt == nil {
		t.Fatal("revoked session should be marked as revoked")
	}

	var tokenCount int

	err = pool.QueryRow(
		context.Background(),
		`SELECT COUNT(*)
     	FROM refresh_tokens
     	WHERE session_id = $1`,
		sessionID,
	).Scan(&tokenCount)

	if err != nil {
		t.Fatal(err)
	}

	if tokenCount != 1 {
		t.Fatalf("expected 1 token, got %d", tokenCount)
	}
}

//go test ./internal/auth -run TestRevokedSession -v
