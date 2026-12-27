package notes

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"unicode/utf8"

	logger "github.com/Triplebond1/secure-notes/internal/loggger"
	"github.com/jackc/pgx/v5"
)

type NoteService struct {
	repo   NoteRepository
	logger *slog.Logger
}

func NewNoteService(repo NoteRepository, logger *slog.Logger) *NoteService {
	return &NoteService{
		repo:   repo,
		logger: logger,
	}
}

func (s *NoteService) CreateNote(
	ctx context.Context,
	userID int64,
	title, content string,
) (Note, error) {

	if userID <= 0 {
		return Note{}, ErrInvalidUserID
	}

	if strings.TrimSpace(title) == "" {
		return Note{}, ErrInvalidTitle
	}

	if utf8.RuneCountInString(title) > 200 {
		return Note{}, ErrInvalidTitle
	}

	if strings.TrimSpace(content) == "" {
		return Note{}, ErrInvalidContent
	}

	if utf8.RuneCountInString(content) > 50000 {
		return Note{}, ErrInvalidContent
	}

	note, err := s.repo.CreateNote(ctx, userID, title, content)
	requestLogger := logger.FromContext(ctx)

	if err != nil {

		requestLogger.ErrorContext(ctx, "failed to create note",
			"user_id", userID,
			"error", err,
		)

		return Note{}, fmt.Errorf("unable to create note: %w", err)
	}

	requestLogger.InfoContext(ctx, "note created",
		"user_id", userID,
		"note_id", note.ID,
	)
	return note, nil
}

func (s *NoteService) CreateNoteIdempotent(
	ctx context.Context,
	userID int64,
	title, content string,
	idempotencyKey string,
) (IdempotencyResult, error) {
	if userID <= 0 {
		return IdempotencyResult{}, ErrInvalidUserID
	}

	if len(idempotencyKey) > 255 {
		return IdempotencyResult{}, ErrInvalidIdempotentKey
	}

	if strings.TrimSpace(idempotencyKey) == "" {
		return IdempotencyResult{}, ErrInvalidIdempotentKey
	}

	if strings.TrimSpace(title) == "" {
		return IdempotencyResult{}, ErrInvalidTitle
	}

	if utf8.RuneCountInString(title) > 200 {
		return IdempotencyResult{}, ErrInvalidTitle
	}

	if strings.TrimSpace(content) == "" {
		return IdempotencyResult{}, ErrInvalidContent
	}

	if utf8.RuneCountInString(content) > 50000 {
		return IdempotencyResult{}, ErrInvalidContent
	}

	requestHash := GenerateRequestHash(title, content)

	res, err := s.repo.CreateNoteIdempotent(ctx, userID, title, content, idempotencyKey, requestHash)

	requestLogger := logger.FromContext(ctx)

	if err != nil {
		if errors.Is(err, ErrIdempotencyKeyConflict) {
			return IdempotencyResult{}, err
		}

		requestLogger.ErrorContext(ctx, "failed to create idempotent note",
			"user_id", userID,
			"error", err,
		)

		return IdempotencyResult{}, fmt.Errorf("unable to create idempotent note: %w", err)
	}

	if res.Replayed {
		requestLogger.InfoContext(ctx, "idempotent note request replayed",
			"user_id", userID,
			"note_id", res.Note.ID,
		)
	} else {
		requestLogger.InfoContext(ctx, "idempotent note created",
			"user_id", userID,
			"note_id", res.Note.ID,
		)
	}

	return res, nil

}

func (s *NoteService) GetAllNotes(
	ctx context.Context,
	userID int64,
) ([]Note, error) {

	if userID <= 0 {
		return nil, ErrInvalidUserID
	}

	notes, err := s.repo.GetAllNotes(ctx, userID)

	if err != nil {
		s.logger.ErrorContext(
			ctx, "failed to get all note",
			"user_id", userID,
			"error", err,
		)

		return nil, fmt.Errorf("unable to get notes: %w", err)
	}

	s.logger.InfoContext(
		ctx, "notes retrieved",
		"user_id", userID,
		"count", len(notes),
	)

	return notes, nil
}

func (s *NoteService) GetNoteByID(
	ctx context.Context,
	noteID, userID int64,
) (Note, error) {

	if noteID <= 0 {
		return Note{}, ErrInvalidNoteID
	}

	if userID <= 0 {
		return Note{}, ErrInvalidUserID
	}

	note, err := s.repo.GetNoteByID(ctx, noteID, userID)

	if err != nil {

		if errors.Is(err, pgx.ErrNoRows) {
			return Note{}, ErrNoteNotFound
		}

		s.logger.ErrorContext(
			ctx, "failed to get note by id",
			"user_id", userID,
			"note_id", noteID,
			"error", err,
		)

		return Note{}, fmt.Errorf("unable to get note by ID: %w", err)
	}

	s.logger.InfoContext(ctx, "note retrieved",
		"user_id", userID,
		"note_id", note.ID,
	)

	return note, nil

}

func (s *NoteService) UpdateNote(
	ctx context.Context,
	noteID, userID int64,
	title, content string,
) (Note, error) {
	if noteID <= 0 {
		return Note{}, ErrInvalidNoteID
	}

	if userID <= 0 {
		return Note{}, ErrInvalidUserID
	}

	if strings.TrimSpace(title) == "" {
		return Note{}, ErrInvalidTitle
	}

	if utf8.RuneCountInString(title) > 200 {
		return Note{}, ErrInvalidTitle
	}

	if strings.TrimSpace(content) == "" {
		return Note{}, ErrInvalidContent
	}

	if utf8.RuneCountInString(content) > 50000 {
		return Note{}, ErrInvalidContent
	}

	note, err := s.repo.UpdateNote(ctx, noteID, userID, title, content)

	if err != nil {

		if errors.Is(err, pgx.ErrNoRows) {
			return Note{}, ErrNoteNotFound
		}

		s.logger.ErrorContext(
			ctx, "failed to update note",
			"user_id", userID,
			"note_id", noteID,
			"error", err,
		)

		return Note{}, fmt.Errorf("unable to update note: %w", err)
	}

	s.logger.InfoContext(ctx, "note updated",
		"user_id", userID,
		"note_id", note.ID,
	)

	return note, nil
}

func (s *NoteService) DeleteNote(
	ctx context.Context,
	noteID, userID int64,
) error {
	if noteID <= 0 {
		return ErrInvalidNoteID
	}

	if userID <= 0 {
		return ErrInvalidUserID
	}

	err := s.repo.DeleteNote(ctx, noteID, userID)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNoteNotFound
		}

		s.logger.ErrorContext(
			ctx, "failed to delete note",
			"user_id", userID,
			"note_id", noteID,
			"error", err,
		)

		return fmt.Errorf("unable to delete note: %w", err)
	}

	s.logger.InfoContext(ctx, "note deleted",
		"user_id", userID,
		"note_id", noteID,
	)

	return nil
}
