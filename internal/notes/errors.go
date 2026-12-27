package notes

import (
	"errors"
)

var (
	ErrInvalidUserID          = errors.New("invalid user ID")
	ErrInvalidTitle           = errors.New("invalid title")
	ErrInvalidContent         = errors.New("invalid content")
	ErrNoteNotFound           = errors.New("note not found")
	ErrNoteNotCreated         = errors.New("unable to create note")
	ErrInvalidNoteID          = errors.New("invalid note ID")
	ErrInvalidIdempotentKey   = errors.New("invalid idempotent key")
	ErrIdempotencyKeyConflict = errors.New("idempotency key already used with different request")
)
