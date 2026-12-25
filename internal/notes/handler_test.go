package notes

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Triplebond1/secure-notes/internal/auth"
)

type fakeServiceInterface struct {
	notes      []Note
	note       Note
	createErr  error
	getErr     error
	getByIDErr error
}

func (n *fakeServiceInterface) CreateNote(
	ctx context.Context, userID int64, title string, content string) (Note, error) {
	if n.createErr != nil {
		return Note{}, n.createErr
	}

	return Note{
		ID:      1,
		UserID:  userID,
		Title:   title,
		Content: content,
	}, nil

}

func (n *fakeServiceInterface) GetAllNotes(ctx context.Context, userID int64) ([]Note, error) {
	if n.getErr != nil {
		return nil, n.getErr
	}
	return n.notes, nil
}

func (n *fakeServiceInterface) GetNoteByID(
	ctx context.Context,
	noteID, userID int64,
) (Note, error) {
	if n.getByIDErr != nil {
		return Note{}, n.getByIDErr
	}
	return n.note, nil
}

func TestCreateNoteHandler_Success(t *testing.T) {
	fakeService := &fakeServiceInterface{}
	handler := NewNoteHandler(fakeService)

	body := `{
        "title": "some title",
        "content": "some contents"
    }`

	req := httptest.NewRequest(
		http.MethodPost,
		"/notes",
		strings.NewReader(body),
	)
	ctx := context.WithValue(req.Context(), auth.UserIDKey, "1")
	req = req.WithContext(ctx)

	recorder := httptest.NewRecorder()

	handler.CreateNote(recorder, req)

	if recorder.Code != http.StatusCreated {
		t.Fatalf(
			"expected status %d, got %d: %s",
			http.StatusCreated,
			recorder.Code,
			recorder.Body.String(),
		)
	}

	var got Note

	if err := json.NewDecoder(recorder.Body).Decode(&got); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if got.ID != 1 {
		t.Fatalf("NoteID should be 1 but got: %v", got.ID)
	}

	if got.Title != "some title" {
		t.Fatalf("Note title should be `some title` but got: %v", got.Title)
	}

	if got.Content != "some contents" {
		t.Fatalf("Note content should be `some contents` but got: %v", got.Content)
	}

	if got.UserID != 0 {
		t.Fatalf("Note userId should be 0 but got: %v", got.UserID)
	}
}

func TestCreateNoteHandler_Unauthorized(t *testing.T) {
	fakeService := &fakeServiceInterface{}
	handler := NewNoteHandler(fakeService)

	body := `{
        "title": "some title",
        "content": "some contents"
    }`

	req := httptest.NewRequest(
		http.MethodPost,
		"/notes",
		strings.NewReader(body),
	)

	recorder := httptest.NewRecorder()

	handler.CreateNote(recorder, req)

	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf(
			"expected status %d, got %d: %s",
			http.StatusUnauthorized,
			recorder.Code,
			recorder.Body.String(),
		)
	}

}

func TestCreateNoteHandler_InvalidJSON(t *testing.T) {
	fakeService := &fakeServiceInterface{}
	handler := NewNoteHandler(fakeService)

	body := `{
        "title": "some title",
        "content": 
    }`

	req := httptest.NewRequest(
		http.MethodPost,
		"/notes",
		strings.NewReader(body),
	)
	ctx := context.WithValue(req.Context(), auth.UserIDKey, "1")
	req = req.WithContext(ctx)

	recorder := httptest.NewRecorder()

	handler.CreateNote(recorder, req)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf(
			"expected status %d, got %d: %s",
			http.StatusBadRequest,
			recorder.Code,
			recorder.Body.String(),
		)
	}
}

func TestCreateNoteHandler_InvalidNote(t *testing.T) {
	fakeService := &fakeServiceInterface{
		createErr: ErrInvalidTitle,
	}
	handler := NewNoteHandler(fakeService)

	body := `{
        "title": "some title",
       "content": "some contents"
    }`

	req := httptest.NewRequest(
		http.MethodPost,
		"/notes",
		strings.NewReader(body),
	)
	ctx := context.WithValue(req.Context(), auth.UserIDKey, "1")
	req = req.WithContext(ctx)

	recorder := httptest.NewRecorder()

	handler.CreateNote(recorder, req)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf(
			"expected status %d, got %d: %s",
			http.StatusBadRequest,
			recorder.Code,
			recorder.Body.String(),
		)
	}
}

func TestCreateNoteHandler_InternalError(t *testing.T) {
	fakeService := &fakeServiceInterface{
		createErr: errors.New("database connection failed"),
	}

	handler := NewNoteHandler(fakeService)

	body := `{
        "title": "some title",
       "content": "some contents"
    }`

	req := httptest.NewRequest(
		http.MethodPost,
		"/notes",
		strings.NewReader(body),
	)
	ctx := context.WithValue(req.Context(), auth.UserIDKey, "1")
	req = req.WithContext(ctx)

	recorder := httptest.NewRecorder()

	handler.CreateNote(recorder, req)

	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf(
			"expected status %d, got %d: %s",
			http.StatusInternalServerError,
			recorder.Code,
			recorder.Body.String(),
		)
	}
}

func TestCreateNoteHandler_EmptyTitle(t *testing.T) {
	fakeService := &fakeServiceInterface{
		createErr: ErrInvalidTitle,
	}
	handler := NewNoteHandler(fakeService)

	body := `{"title":"","content":"some content"}`

	req := httptest.NewRequest(http.MethodPost, "/notes", strings.NewReader(body))
	ctx := context.WithValue(req.Context(), auth.UserIDKey, "1")
	req = req.WithContext(ctx)

	recorder := httptest.NewRecorder()
	handler.CreateNote(recorder, req)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", recorder.Code)
	}
}

func TestCreateNoteHandler_EmptyContent(t *testing.T) {
	fakeService := &fakeServiceInterface{
		createErr: ErrInvalidContent,
	}
	handler := NewNoteHandler(fakeService)

	body := `{"title":"some title","content":""}`

	req := httptest.NewRequest(http.MethodPost, "/notes", strings.NewReader(body))
	ctx := context.WithValue(req.Context(), auth.UserIDKey, "1")
	req = req.WithContext(ctx)

	recorder := httptest.NewRecorder()
	handler.CreateNote(recorder, req)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", recorder.Code)
	}
}

func TestCreateNoteHandler_UnknownField(t *testing.T) {
	fakeService := &fakeServiceInterface{}
	handler := NewNoteHandler(fakeService)

	body := `{
		"title": "some title",
		"content": "some content",
		"user_id": 999
	}`

	req := httptest.NewRequest(http.MethodPost, "/notes", strings.NewReader(body))
	ctx := context.WithValue(req.Context(), auth.UserIDKey, "1")
	req = req.WithContext(ctx)

	recorder := httptest.NewRecorder()
	handler.CreateNote(recorder, req)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", recorder.Code)
	}
}
