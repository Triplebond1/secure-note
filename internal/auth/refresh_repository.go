package auth

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type RefreshTokenRecord struct {
	ID               int64
	SessionID        int64
	TokenHash        string
	ParentTokenID    *int64
	ExpiresAt        time.Time
	UsedAt           *time.Time
	RevokedAt        *time.Time
	SessionExpiresAt time.Time
	SessionRevokedAt *time.Time
	UserID           int64
}

type RefreshTokenRepository interface {
	Rotate(
		ctx context.Context,
		tokenHash string,
		replacementHash string) (int64, error)

	CreateSession(
		ctx context.Context,
		userID int64,
		deviceName string,
		userAgent string,
		ipAddress string,
		tokenHash string,
	) error
}

type PostgresRefreshTokenRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresRefreshTokenRepository(
	pool *pgxpool.Pool,
) *PostgresRefreshTokenRepository {
	return &PostgresRefreshTokenRepository{
		pool: pool,
	}
}

func (r *PostgresRefreshTokenRepository) GetByHashForUpdate(
	ctx context.Context,
	tx pgx.Tx,
	tokenHash string,
) (*RefreshTokenRecord, error) {

	var record RefreshTokenRecord

	err := tx.QueryRow(ctx,
		`SELECT
			rt.id,
			rt.session_id,
			rt.token_hash,
			rt.parent_token_id,
			rt.expires_at,
			rt.used_at,
			rt.revoked_at,
			s.expires_at,
			s.revoked_at,
			s.user_id
		FROM refresh_tokens rt
		JOIN sessions s ON s.id = rt.session_id
		WHERE rt.token_hash = $1
		FOR UPDATE OF rt, s`, tokenHash).Scan(
		&record.ID,
		&record.SessionID,
		&record.TokenHash,
		&record.ParentTokenID,
		&record.ExpiresAt,
		&record.UsedAt,
		&record.RevokedAt,
		&record.SessionExpiresAt,
		&record.SessionRevokedAt,
		&record.UserID,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrRefreshTokenNotFound
	}

	if err != nil {
		return nil, err
	}

	return &record, nil
}

func (r *PostgresRefreshTokenRepository) Rotate(
	ctx context.Context,
	tokenHash string,
	replacementHash string,
) (int64, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)

	record, err := r.GetByHashForUpdate(ctx, tx, tokenHash)
	if err != nil {
		return 0, err
	}

	if record.UsedAt != nil {
		// Revoke the entire session.
		_, err = tx.Exec(
			ctx,
			`UPDATE sessions
         SET revoked_at = COALESCE(revoked_at, NOW())
         WHERE id = $1`,
			record.SessionID,
		)
		if err != nil {
			return 0, err
		}

		// Revoke every refresh token belonging to this session.
		_, err = tx.Exec(
			ctx,
			`UPDATE refresh_tokens
         SET revoked_at = COALESCE(revoked_at, NOW())
         WHERE session_id = $1`,
			record.SessionID,
		)
		if err != nil {
			return 0, err
		}

		// Persist revocation before returning the reuse error.
		if err := tx.Commit(ctx); err != nil {
			return 0, err
		}

		return 0, ErrRefreshTokenReused
	}

	if record.RevokedAt != nil {
		return 0, ErrRefreshTokenRevoked
	}

	if !record.ExpiresAt.After(time.Now()) {
		return 0, ErrRefreshTokenExpired
	}

	if record.SessionRevokedAt != nil {
		return 0, ErrSessionRevoked
	}

	if !record.SessionExpiresAt.After(time.Now()) {
		return 0, ErrSessionExpired
	}

	tag, err := tx.Exec(
		ctx,
		`UPDATE refresh_tokens
     SET used_at = NOW()
     WHERE id = $1 AND used_at IS NULL`,
		record.ID,
	)
	if err != nil {
		return 0, err
	}

	if tag.RowsAffected() != 1 {
		return 0, ErrRefreshTokenReused
	}

	_, err = tx.Exec(
		ctx,
		`INSERT INTO refresh_tokens (
        session_id,
        token_hash,
        parent_token_id,
        expires_at
    )
    VALUES ($1, $2, $3, $4)`,
		record.SessionID,
		replacementHash,
		record.ID,
		time.Now().Add(30*24*time.Hour),
	)
	if err != nil {
		return 0, err
	}

	_, err = tx.Exec(
		ctx,
		`UPDATE sessions
     SET last_used_at = NOW()
     WHERE id = $1`,
		record.SessionID,
	)
	if err != nil {
		return 0, err
	}

	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}

	return record.UserID, nil
}

func (r *PostgresRefreshTokenRepository) CreateSession(
	ctx context.Context,
	userID int64,
	deviceName string,
	userAgent string,
	ipAddress string,
	tokenHash string,
) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	expiresAt := time.Now().Add(30 * 24 * time.Hour)

	var sessionID int64

	err = tx.QueryRow(
		ctx,
		`INSERT INTO sessions (user_id, device_name, user_agent, ip_address, expires_at)
		 VALUES ($1, $2, $3, $4, $5)
		 RETURNING id`,
		userID,
		deviceName,
		userAgent,
		ipAddress,
		expiresAt,
	).Scan(&sessionID)

	if err != nil {
		return err
	}

	_, err = tx.Exec(
		ctx,
		`INSERT INTO refresh_tokens (session_id, token_hash, expires_at)
		 VALUES ($1, $2, $3)`,
		sessionID,
		tokenHash,
		expiresAt,
	)

	if err != nil {
		return err
	}

	if err := tx.Commit(ctx); err != nil {
		return err
	}

	return nil
}
