package users

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{
		pool: pool,
	}
}

func (r *PostgresRepository) Create(
	ctx context.Context,
	email string,
	passwordHash string,
) (*User, error) {

	user := &User{}

	err := r.pool.QueryRow(
		ctx,
		`INSERT INTO users (email, password_hash)
         VALUES ($1, $2)
         RETURNING id, email, created_at`,
		email,
		passwordHash,
	).Scan(
		&user.ID,
		&user.Email,
		&user.CreatedAt,
	)

	if err != nil {
		var pgErr *pgconn.PgError

		if errors.As(err, &pgErr) &&
			pgErr.Code == "23505" &&
			pgErr.ConstraintName == "users_email_key" {
			return nil, ErrEmailExists
		}
		return nil, err
	}

	return user, nil
}

func (r *PostgresRepository) GetByEmail(
	ctx context.Context,
	email string,
) (*UserCredentials, error) {

	credentials := &UserCredentials{}

	err := r.pool.QueryRow(
		ctx,
		`SELECT id, email, password_hash, created_at
         FROM users
         WHERE email = $1`,
		email,
	).Scan(
		&credentials.User.ID,
		&credentials.User.Email,
		&credentials.PasswordHash,
		&credentials.User.CreatedAt,
	)

	if err != nil {

		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}

	return credentials, nil
}

var _ Repository = (*PostgresRepository)(nil)
