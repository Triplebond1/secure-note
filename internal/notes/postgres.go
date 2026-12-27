package notes

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type IdempotencyResult struct {
	Note       Note
	StatusCode int
	Replayed   bool
}

type Idempotency struct {
	RequestHash string
	Response    []byte
	StatusCode  int
}

type PostgresNoteRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresNoteRepository(
	pool *pgxpool.Pool,
) *PostgresNoteRepository {
	return &PostgresNoteRepository{
		pool: pool,
	}
}

func (n *PostgresNoteRepository) GetAllNotes(
	ctx context.Context,
	userID int64) ([]Note, error) {

	rows, err := n.pool.Query(ctx,
		`SELECT id, user_id, title, content, created_at, updated_at
		FROM notes
		WHERE user_id = $1
		ORDER BY created_at DESC;`, userID)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	notes := make([]Note, 0)

	for rows.Next() {
		var note Note

		err := rows.Scan(
			&note.ID,
			&note.UserID,
			&note.Title,
			&note.Content,
			&note.CreatedAt,
			&note.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}

		notes = append(notes, note)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return notes, nil
}

func (n *PostgresNoteRepository) CreateNote(
	ctx context.Context,
	userID int64,
	title, content string,
) (Note, error) {

	var note Note

	err := n.pool.QueryRow(ctx,
		`INSERT INTO notes (user_id, title, content)
		VALUES ($1, $2, $3)
		RETURNING id, user_id, title, content, created_at, updated_at;`,
		userID, title, content).Scan(
		&note.ID,
		&note.UserID,
		&note.Title,
		&note.Content,
		&note.CreatedAt,
		&note.UpdatedAt,
	)

	if err != nil {
		return Note{}, err
	}

	return note, nil

}

func (n *PostgresNoteRepository) CreateNoteIdempotent(
	ctx context.Context,
	userID int64,
	title string, content string,
	idempotencyKey string, requestHash string,
) (IdempotencyResult, error) {

	tx, err := n.pool.Begin(ctx)
	if err != nil {
		return IdempotencyResult{}, err
	}
	defer tx.Rollback(ctx)

	var id int64

	err = tx.QueryRow(ctx, `
    INSERT INTO idempotency_keys (user_id, key, request_hash)
    VALUES ($1, $2, $3)
    ON CONFLICT (user_id, key) DO NOTHING
    RETURNING id
`, userID, idempotencyKey, requestHash).Scan(&id)

	keyClaimed := err == nil

	if !keyClaimed && !errors.Is(err, pgx.ErrNoRows) {
		return IdempotencyResult{}, err
	}

	if !keyClaimed {
		var idempResponse Idempotency

		err := tx.QueryRow(
			ctx, `
			SELECT request_hash, response, status_code
			FROM idempotency_keys
			WHERE user_id = $1 AND key = $2;`, userID, idempotencyKey,
		).Scan(
			&idempResponse.RequestHash,
			&idempResponse.Response,
			&idempResponse.StatusCode,
		)

		if err != nil {
			return IdempotencyResult{}, err
		}

		if idempResponse.RequestHash != requestHash {
			return IdempotencyResult{}, ErrIdempotencyKeyConflict
		}

		var note Note

		if err := json.Unmarshal(idempResponse.Response, &note); err != nil {
			return IdempotencyResult{}, err
		}

		return IdempotencyResult{
			Note:       note,
			StatusCode: idempResponse.StatusCode,
			Replayed:   true,
		}, nil

	}

	var note Note

	err = tx.QueryRow(ctx,
		`INSERT INTO notes (user_id, title, content)
		VALUES ($1, $2, $3)
		RETURNING id, user_id, title, content, created_at, updated_at;`,
		userID, title, content).Scan(
		&note.ID,
		&note.UserID,
		&note.Title,
		&note.Content,
		&note.CreatedAt,
		&note.UpdatedAt,
	)

	if err != nil {
		return IdempotencyResult{}, err
	}

	response, err := json.Marshal(note)

	if err != nil {
		return IdempotencyResult{}, err
	}

	tag, err := tx.Exec(ctx, `
    UPDATE idempotency_keys
    SET response = $1, status_code = $2
    WHERE id = $3
`, response, http.StatusCreated, id)

	if err != nil {
		return IdempotencyResult{}, err
	}

	if tag.RowsAffected() != 1 {
		return IdempotencyResult{}, errors.New("failed to update idempotency record")
	}

	if err := tx.Commit(ctx); err != nil {
		return IdempotencyResult{}, err
	}

	return IdempotencyResult{
		Note:       note,
		StatusCode: http.StatusCreated,
		Replayed:   false,
	}, nil
}

func (n *PostgresNoteRepository) GetNoteByID(
	ctx context.Context,
	noteID, userID int64,
) (Note, error) {
	var note Note

	err := n.pool.QueryRow(ctx, `
        SELECT id, user_id, title, content, created_at, updated_at
        FROM notes
        WHERE id = $1 AND user_id = $2;
    `, noteID, userID).Scan(
		&note.ID,
		&note.UserID,
		&note.Title,
		&note.Content,
		&note.CreatedAt,
		&note.UpdatedAt,
	)

	if err != nil {
		return Note{}, err
	}

	return note, nil
}

func (n *PostgresNoteRepository) UpdateNote(
	ctx context.Context,
	noteID, userID int64,
	title, content string,
) (Note, error) {
	var note Note

	err := n.pool.QueryRow(ctx, `
        UPDATE notes
        SET title = $1, content = $2
        WHERE id = $3 AND user_id = $4
        RETURNING id, user_id, title, content, created_at, updated_at
    `, title, content, noteID, userID).Scan(
		&note.ID,
		&note.UserID,
		&note.Title,
		&note.Content,
		&note.CreatedAt,
		&note.UpdatedAt,
	)

	if err != nil {
		return Note{}, err
	}

	return note, nil
}

func (n *PostgresNoteRepository) DeleteNote(
	ctx context.Context,
	noteID, userID int64,
) error {

	commandTag, err := n.pool.Exec(ctx, `
        DELETE FROM notes
        WHERE id = $1 AND user_id = $2
    `, noteID, userID)

	if err != nil {
		return err
	}

	if commandTag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}

	return nil
}
