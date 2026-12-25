package notes

import "context"

type NoteRepository interface {
	GetAllNotes(ctx context.Context, userID int64) ([]Note, error)

	CreateNote(
		ctx context.Context,
		userID int64,
		title, content string,
	) (Note, error)

	GetNoteByID(ctx context.Context, noteID, userID int64) (Note, error)

	UpdateNote(
		ctx context.Context,
		noteID, userID int64,
		title, content string,
	) (Note, error)

	DeleteNote(
		ctx context.Context,
		noteID, userID int64,
	) error
}
