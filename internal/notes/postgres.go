package notes

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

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
