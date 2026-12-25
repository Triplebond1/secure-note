package notes

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
)

type NoteService struct {
	repo NoteRepository
}

func NewNoteService(repo NoteRepository) *NoteService {
	return &NoteService{
		repo: repo,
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

	if err != nil {
		return Note{}, fmt.Errorf("unable to create notes: %w", err)
	}

	return note, nil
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
		return nil, fmt.Errorf("unable to get notes: %w", err)
	}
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

		return Note{}, fmt.Errorf("unable to get note by ID: %w", err)
	}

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

		return Note{}, fmt.Errorf("unable to update note: %w", err)
	}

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

		return fmt.Errorf("unable to delete note: %w", err)
	}

	return nil
}
