package notes

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
)

type fakeNoteRepository struct {
	notes        []Note
	note         Note
	statusCode   int
	replayed     bool
	createErr    error
	createIdmErr error
	getErr       error
	getByIDErr   error
	updateErr    error
	deleteErr    error
}

func (f *fakeNoteRepository) GetAllNotes(
	ctx context.Context,
	userID int64,
) ([]Note, error) {
	return f.notes, f.getErr
}

func (f *fakeNoteRepository) CreateNote(
	ctx context.Context,
	userID int64,
	title, content string,
) (Note, error) {
	if f.createErr != nil {
		return Note{}, f.createErr
	}

	return Note{
		ID:      1,
		UserID:  userID,
		Title:   title,
		Content: content,
	}, nil
}

func (f *fakeNoteRepository) CreateNoteIdempotent(
	ctx context.Context,
	userID int64,
	title string, content string,
	idempotencyKey string, requestHash string,
) (IdempotencyResult, error) {
	if f.createIdmErr != nil {
		return IdempotencyResult{}, f.createIdmErr
	}

	var note = Note{
		ID:      1,
		UserID:  userID,
		Title:   title,
		Content: content,
	}

	return IdempotencyResult{
		Note:       note,
		StatusCode: f.statusCode,
		Replayed:   f.replayed,
	}, nil
}

func (f *fakeNoteRepository) GetNoteByID(
	ctx context.Context,
	noteID, userID int64,
) (Note, error) {
	if f.getByIDErr != nil {
		return Note{}, f.getByIDErr
	}

	return f.note, nil
}

func (f *fakeNoteRepository) UpdateNote(
	ctx context.Context,
	noteID, userID int64,
	title, content string,
) (Note, error) {
	if f.updateErr != nil {
		return Note{}, f.updateErr
	}

	return Note{
		ID:      noteID,
		UserID:  userID,
		Title:   title,
		Content: content,
	}, nil
}

func (f *fakeNoteRepository) DeleteNote(
	ctx context.Context,
	noteID, userID int64,
) error {
	if f.deleteErr != nil {
		return f.deleteErr
	}

	return nil
}

//////////////////////////////////
//CREATE NOTE TEST
/////////////////////////////////

func TestCreateNote_EmptyTitle(t *testing.T) {
	repo := &fakeNoteRepository{}
	service := NewNoteService(repo, slog.Default())

	ctx := context.Background()

	_, err := service.CreateNote(ctx, 1, "", "some content")

	if err == nil {
		t.Fatal("expected an error for empty title")
	}

}

func TestCreateNote_WhitespaceTitle(t *testing.T) {
	repo := &fakeNoteRepository{}
	service := NewNoteService(repo, slog.Default())

	ctx := context.Background()

	_, err := service.CreateNote(ctx, 1, " ", "some content")

	if err == nil {
		t.Fatal("expected an error for empty title")
	}
}

func TestCreateNote_Success(t *testing.T) {
	repo := &fakeNoteRepository{}
	service := NewNoteService(repo, slog.Default())

	ctx := context.Background()

	note, err := service.CreateNote(ctx, 1, "a title", "some content")

	if err != nil {
		t.Fatal("expected no error at all")
	}

	if note.UserID != 1 {
		t.Fatal("expect user_id to be 1")
	}

	if note.Content != "some content" {
		t.Fatalf("expect content %q, got %q:", "some content", note.Content)
	}

	if note.Title != "a title" {
		t.Fatalf("expected title %q, got %q", "a title", note.Title)
	}
}

func TestCreateNoteMaxLenValidity(t *testing.T) {
	repo := &fakeNoteRepository{}
	service := NewNoteService(repo, slog.Default())

	ctx := context.Background()

	title := strings.Repeat("a", 201)

	_, err := service.CreateNote(ctx, 1, title, "some content")

	if err == nil {
		t.Fatalf("expected error title must not exceed 200 character %v", err)
	}

}

func TestCreateNote_EmptyContent(t *testing.T) {
	repo := &fakeNoteRepository{}
	service := NewNoteService(repo, slog.Default())

	_, err := service.CreateNote(
		context.Background(), 1, "Valid title", "",
	)

	if err == nil {
		t.Fatal("expected error for empty content")
	}
}

func TestCreateNote_ContentTooLong(t *testing.T) {
	repo := &fakeNoteRepository{}
	service := NewNoteService(repo, slog.Default())

	content := strings.Repeat("a", 50001)

	_, err := service.CreateNote(
		context.Background(), 1, "Valid title", content,
	)

	if err == nil {
		t.Fatal("expected error for content exceeding 50000 characters")
	}
}

func TestCreateNote_InvalidUserID(t *testing.T) {
	repo := &fakeNoteRepository{}
	service := NewNoteService(repo, slog.Default())

	_, err := service.CreateNote(
		context.Background(), 0, "Valid title", "Valid content",
	)

	if err == nil {
		t.Fatal("expected error for invalid user ID")
	}
}

func TestCreateNote_RepositoryError(t *testing.T) {
	expectedErr := errors.New("database unavailable")

	repo := &fakeNoteRepository{
		createErr: expectedErr,
	}
	service := NewNoteService(repo, slog.Default())

	_, err := service.CreateNote(
		context.Background(), 1, "Valid title", "Valid content",
	)

	if !errors.Is(err, expectedErr) {
		t.Fatalf("expected repository error to be preserved, got %v", err)
	}
}

///////////////////////////////////
//GET ALL NOTE TEST
//////////////////////////////////

func TestGetAllNotes_Success(t *testing.T) {
	expectedNotes := []Note{
		{ID: 1, UserID: 1, Title: "First", Content: "First content"},
		{ID: 2, UserID: 1, Title: "Second", Content: "Second content"},
	}

	repo := &fakeNoteRepository{
		notes: expectedNotes,
	}
	service := NewNoteService(repo, slog.Default())

	notes, err := service.GetAllNotes(context.Background(), 1)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(notes) != 2 {
		t.Fatalf("expected 2 notes, got %d", len(notes))
	}

	if notes[0].Title != "First" {
		t.Fatalf("expected First, got %q", notes[0].Title)
	}
}

func TestGetAllNotes_InvalidUserID(t *testing.T) {
	repo := &fakeNoteRepository{}
	service := NewNoteService(repo, slog.Default())

	_, err := service.GetAllNotes(context.Background(), 0)

	if err == nil {
		t.Fatal("expected error for invalid user ID")
	}
}

func TestGetAllNotes_RepositoryError(t *testing.T) {
	expectedErr := errors.New("database unavailable")

	repo := &fakeNoteRepository{
		getErr: expectedErr,
	}
	service := NewNoteService(repo, slog.Default())

	_, err := service.GetAllNotes(context.Background(), 1)

	if !errors.Is(err, expectedErr) {
		t.Fatalf("expected repository error to be preserved, got %v", err)
	}
}

//go test ./internal/notes -run TestCreateNote_EmptyTitle -v

/////////////////////////////////
//UPDATE BY ID TEST
////////////////////////////////

func TestGetNoteByID_Success(t *testing.T) {
	repo := &fakeNoteRepository{
		note: Note{
			ID:      1,
			UserID:  1,
			Title:   "Test note",
			Content: "Some content",
		},
	}

	service := NewNoteService(repo, slog.Default())

	ctx := context.Background()

	note, err := service.GetNoteByID(ctx, 1, 1)
	if err != nil {
		t.Fatalf("unable to get note by ID: %v", err)
	}

	if note.ID != 1 {
		t.Errorf("expected note ID 1, got %d", note.ID)
	}

	if note.UserID != 1 {
		t.Errorf("expected user ID 1, got %d", note.UserID)
	}

	if note.Title != "Test note" {
		t.Errorf("expected title 'Test note', got %q", note.Title)
	}

	if note.Content != "Some content" {
		t.Errorf("expected content 'Some content', got %q", note.Content)
	}
}

func TestGetNoteByID_InvalidNoteID(t *testing.T) {
	repo := &fakeNoteRepository{}
	service := NewNoteService(repo, slog.Default())

	_, err := service.GetNoteByID(context.Background(), 0, 1)

	if !errors.Is(err, ErrInvalidNoteID) {
		t.Fatalf("expected ErrInvalidNoteID, got %v", err)
	}
}

func TestGetNoteByID_InvalidUserID(t *testing.T) {
	repo := &fakeNoteRepository{}
	service := NewNoteService(repo, slog.Default())

	_, err := service.GetNoteByID(context.Background(), 1, 0)

	if !errors.Is(err, ErrInvalidUserID) {
		t.Fatalf("expected ErrInvalidUserID, got %v", err)
	}
}

func TestGetNoteByID_NotFound(t *testing.T) {
	repo := &fakeNoteRepository{
		getByIDErr: pgx.ErrNoRows,
	}
	service := NewNoteService(repo, slog.Default())

	_, err := service.GetNoteByID(context.Background(), 1, 1)

	if !errors.Is(err, ErrNoteNotFound) {
		t.Fatalf("expected ErrNoteNotFound, got %v", err)
	}
}

func TestGetNoteByID_RepositoryError(t *testing.T) {
	expectedErr := errors.New("database connection failed")

	repo := &fakeNoteRepository{
		getByIDErr: expectedErr,
	}
	service := NewNoteService(repo, slog.Default())

	_, err := service.GetNoteByID(context.Background(), 1, 1)

	if err == nil {
		t.Fatal("expected repository error, got nil")
	}

	if !errors.Is(err, expectedErr) {
		t.Fatalf("expected wrapped repository error, got %v", err)
	}
}

///////////////////////////////
// UPDATE TEST
///////////////////////////////

func TestUpdateNote_Success(t *testing.T) {
	repo := &fakeNoteRepository{}
	service := NewNoteService(repo, slog.Default())

	note, err := service.UpdateNote(
		context.Background(), 1, 1, "Updated title", "Updated content",
	)

	if err != nil {
		t.Fatalf("expected success, got %v", err)
	}

	if note.ID != 1 || note.UserID != 1 {
		t.Fatalf("unexpected note IDs: %+v", note)
	}

	if note.Title != "Updated title" || note.Content != "Updated content" {
		t.Fatalf("unexpected note content: %+v", note)
	}
}

func TestUpdateNote_InvalidNoteID(t *testing.T) {
	service := NewNoteService(&fakeNoteRepository{}, slog.Default())

	_, err := service.UpdateNote(context.Background(), 0, 1, "Title", "Content")

	if !errors.Is(err, ErrInvalidNoteID) {
		t.Fatalf("expected ErrInvalidNoteID, got %v", err)
	}
}

func TestUpdateNote_InvalidUserID(t *testing.T) {
	service := NewNoteService(&fakeNoteRepository{}, slog.Default())

	_, err := service.UpdateNote(context.Background(), 1, 0, "Title", "Content")

	if !errors.Is(err, ErrInvalidUserID) {
		t.Fatalf("expected ErrInvalidUserID, got %v", err)
	}
}

func TestUpdateNote_EmptyTitle(t *testing.T) {
	service := NewNoteService(&fakeNoteRepository{}, slog.Default())

	_, err := service.UpdateNote(context.Background(), 1, 1, "   ", "Content")

	if !errors.Is(err, ErrInvalidTitle) {
		t.Fatalf("expected ErrInvalidTitle, got %v", err)
	}
}

func TestUpdateNote_TitleTooLong(t *testing.T) {
	service := NewNoteService(&fakeNoteRepository{}, slog.Default())

	title := strings.Repeat("a", 201)

	_, err := service.UpdateNote(context.Background(), 1, 1, title, "Content")

	if !errors.Is(err, ErrInvalidTitle) {
		t.Fatalf("expected ErrInvalidTitle, got %v", err)
	}
}

func TestUpdateNote_EmptyContent(t *testing.T) {
	service := NewNoteService(&fakeNoteRepository{}, slog.Default())

	_, err := service.UpdateNote(context.Background(), 1, 1, "Title", "   ")

	if !errors.Is(err, ErrInvalidContent) {
		t.Fatalf("expected ErrInvalidContent, got %v", err)
	}
}

func TestUpdateNote_ContentTooLong(t *testing.T) {
	service := NewNoteService(&fakeNoteRepository{}, slog.Default())

	content := strings.Repeat("a", 50001)

	_, err := service.UpdateNote(context.Background(), 1, 1, "Title", content)

	if !errors.Is(err, ErrInvalidContent) {
		t.Fatalf("expected ErrInvalidContent, got %v", err)
	}
}

func TestUpdateNote_NotFound(t *testing.T) {
	repo := &fakeNoteRepository{
		updateErr: pgx.ErrNoRows,
	}

	service := NewNoteService(repo, slog.Default())

	_, err := service.UpdateNote(context.Background(), 1, 1, "Title", "Content")

	if !errors.Is(err, ErrNoteNotFound) {
		t.Fatalf("expected ErrNoteNotFound, got %v", err)
	}
}

func TestUpdateNote_RepositoryError(t *testing.T) {
	expectedErr := errors.New("database connection failed")

	repo := &fakeNoteRepository{
		updateErr: expectedErr,
	}

	service := NewNoteService(repo, slog.Default())

	_, err := service.UpdateNote(context.Background(), 1, 1, "Title", "Content")

	if !errors.Is(err, expectedErr) {
		t.Fatalf("expected wrapped repository error, got %v", err)
	}
}

//////////////////////////////////
//DELETE TEST
/////////////////////////////////

func TestDeleteNote_Success(t *testing.T) {
	service := NewNoteService(&fakeNoteRepository{}, slog.Default())

	err := service.DeleteNote(context.Background(), 1, 1)

	if err != nil {
		t.Fatalf("expected successful deletion, got %v", err)
	}
}

func TestDeleteNote_InvalidNoteID(t *testing.T) {
	service := NewNoteService(&fakeNoteRepository{}, slog.Default())

	err := service.DeleteNote(context.Background(), 0, 1)

	if !errors.Is(err, ErrInvalidNoteID) {
		t.Fatalf("expected ErrInvalidNoteID, got %v", err)
	}
}

func TestDeleteNote_InvalidUserID(t *testing.T) {
	service := NewNoteService(&fakeNoteRepository{}, slog.Default())

	err := service.DeleteNote(context.Background(), 1, 0)

	if !errors.Is(err, ErrInvalidUserID) {
		t.Fatalf("expected ErrInvalidUserID, got %v", err)
	}
}

func TestDeleteNote_NotFound(t *testing.T) {
	repo := &fakeNoteRepository{
		deleteErr: pgx.ErrNoRows,
	}
	service := NewNoteService(repo, slog.Default())

	err := service.DeleteNote(context.Background(), 1, 1)

	if !errors.Is(err, ErrNoteNotFound) {
		t.Fatalf("expected ErrNoteNotFound, got %v", err)
	}
}

func TestDeleteNote_RepositoryError(t *testing.T) {
	expectedErr := errors.New("database connection failed")

	repo := &fakeNoteRepository{
		deleteErr: expectedErr,
	}
	service := NewNoteService(repo, slog.Default())

	err := service.DeleteNote(context.Background(), 1, 1)

	if !errors.Is(err, expectedErr) {
		t.Fatalf("expected wrapped repository error, got %v", err)
	}
}
