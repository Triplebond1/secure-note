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

func (n *fakeServiceInterface) CreateNoteIdempotent(
	ctx context.Context,
	userID int64,
	title string, content string,
	idempotencyKey string,
) (IdempotencyResult, error) {
	if n.createIdmErr != nil {
		return IdempotencyResult{}, n.createIdmErr
	}

	var note = Note{
		ID:      1,
		UserID:  userID,
		Title:   title,
		Content: content,
	}

	return IdempotencyResult{
		Note:       note,
		StatusCode: n.statusCode,
		Replayed:   n.replayed,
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

func (n *fakeServiceInterface) UpdateNote(
	ctx context.Context,
	noteID, userID int64,
	title, content string,
) (Note, error) {
	if n.updateErr != nil {
		return Note{}, n.updateErr
	}

	return Note{
		ID:      noteID,
		UserID:  userID,
		Title:   title,
		Content: content,
	}, nil

}

func (n *fakeServiceInterface) DeleteNote(
	ctx context.Context,
	noteID, userID int64,
) error {

	if n.deleteErr != nil {
		return n.deleteErr
	}

	return nil
}

///////////////////////////////
//CREATE NOTE TEST
//////////////////////////////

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

////////////////////////////////
//GET NOTE BY ID TEST
///////////////////////////////

func TestGetNoteByIDHandler_Success(t *testing.T) {
	service := &fakeServiceInterface{
		note: Note{
			ID:      1,
			UserID:  1,
			Title:   "Test note",
			Content: "Some content",
		},
	}

	handler := NewNoteHandler(service)

	req := httptest.NewRequest(http.MethodGet, "/notes/1", nil)
	ctx := context.WithValue(req.Context(), auth.UserIDKey, "1")
	req = req.WithContext(ctx)
	req.SetPathValue("id", "1")

	rr := httptest.NewRecorder()

	handler.GetNoteByID(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d: %s", rr.Code, rr.Body.String())
	}

	var note Note
	if err := json.NewDecoder(rr.Body).Decode(&note); err != nil {
		t.Fatalf("unable to decode response: %v", err)
	}

	if note.ID != 1 || note.Title != "Test note" {
		t.Fatalf("unexpected note returned: %+v", note)
	}
}

func TestGetNoteByIDHandler_Unauthorized(t *testing.T) {
	handler := NewNoteHandler(&fakeServiceInterface{})

	req := httptest.NewRequest(http.MethodGet, "/notes/1", nil)
	rr := httptest.NewRecorder()

	handler.GetNoteByID(rr, req)

	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rr.Code)
	}
}

func TestGetNoteByIDHandler_InvalidID(t *testing.T) {
	handler := NewNoteHandler(&fakeServiceInterface{})

	req := httptest.NewRequest(http.MethodGet, "/notes/abc", nil)
	ctx := context.WithValue(req.Context(), auth.UserIDKey, "1")
	req = req.WithContext(ctx)

	rr := httptest.NewRecorder()

	handler.GetNoteByID(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rr.Code)
	}
}

func TestGetNoteByIDHandler_NotFound(t *testing.T) {
	service := &fakeServiceInterface{
		getByIDErr: ErrNoteNotFound,
	}

	handler := NewNoteHandler(service)

	req := httptest.NewRequest(http.MethodGet, "/notes/1", nil)
	ctx := context.WithValue(req.Context(), auth.UserIDKey, "1")
	req = req.WithContext(ctx)
	req.SetPathValue("id", "1")

	rr := httptest.NewRecorder()

	handler.GetNoteByID(rr, req)

	if rr.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d: %s", rr.Code, rr.Body.String())
	}
}

func TestGetNoteByIDHandler_InternalError(t *testing.T) {
	service := &fakeServiceInterface{
		getByIDErr: errors.New("database connection failed"),
	}

	handler := NewNoteHandler(service)

	req := httptest.NewRequest(http.MethodGet, "/notes/1", nil)
	ctx := context.WithValue(req.Context(), auth.UserIDKey, "1")
	req = req.WithContext(ctx)
	req.SetPathValue("id", "1")

	rr := httptest.NewRecorder()

	handler.GetNoteByID(rr, req)

	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", rr.Code)
	}
}

///////////////////////////////////////
// UPDATE NOTE TEST
//////////////////////////////////////

func TestUpdateNoteHandler_Success(t *testing.T) {
	service := &fakeServiceInterface{
		note: Note{
			ID:      1,
			UserID:  1,
			Title:   "Updated title",
			Content: "Updated content",
		},
	}

	handler := NewNoteHandler(service)

	body := `{"title":"Updated title","content":"Updated content"}`
	req := httptest.NewRequest(http.MethodPut, "/notes/1", strings.NewReader(body))
	req.SetPathValue("id", "1")

	ctx := context.WithValue(req.Context(), auth.UserIDKey, "1")
	req = req.WithContext(ctx)

	rr := httptest.NewRecorder()
	handler.UpdateNote(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rr.Code, rr.Body.String())
	}

	var note Note
	if err := json.NewDecoder(rr.Body).Decode(&note); err != nil {
		t.Fatalf("unable to decode response: %v", err)
	}

	if note.Title != "Updated title" || note.Content != "Updated content" {
		t.Fatalf("unexpected note: %+v", note)
	}
}

func TestUpdateNoteHandler_Unauthorized(t *testing.T) {
	handler := NewNoteHandler(&fakeServiceInterface{})

	req := httptest.NewRequest(http.MethodPut, "/notes/1", nil)
	req.SetPathValue("id", "1")

	rr := httptest.NewRecorder()
	handler.UpdateNote(rr, req)

	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rr.Code)
	}
}

func TestUpdateNoteHandler_InvalidID(t *testing.T) {
	handler := NewNoteHandler(&fakeServiceInterface{})

	req := httptest.NewRequest(http.MethodPut, "/notes/abc", strings.NewReader(`{"title":"Title","content":"Content"}`))
	req.SetPathValue("id", "abc")

	ctx := context.WithValue(req.Context(), auth.UserIDKey, "1")
	req = req.WithContext(ctx)

	rr := httptest.NewRecorder()
	handler.UpdateNote(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rr.Code)
	}
}

func TestUpdateNoteHandler_InvalidJSON(t *testing.T) {
	handler := NewNoteHandler(&fakeServiceInterface{})

	req := httptest.NewRequest(http.MethodPut, "/notes/1", strings.NewReader(`{"title":`))
	req.SetPathValue("id", "1")

	ctx := context.WithValue(req.Context(), auth.UserIDKey, "1")
	req = req.WithContext(ctx)

	rr := httptest.NewRecorder()
	handler.UpdateNote(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rr.Code)
	}
}

func TestUpdateNoteHandler_NotFound(t *testing.T) {
	service := &fakeServiceInterface{
		updateErr: ErrNoteNotFound,
	}

	handler := NewNoteHandler(service)

	req := httptest.NewRequest(http.MethodPut, "/notes/1", strings.NewReader(`{"title":"Title","content":"Content"}`))
	req.SetPathValue("id", "1")

	ctx := context.WithValue(req.Context(), auth.UserIDKey, "1")
	req = req.WithContext(ctx)

	rr := httptest.NewRecorder()
	handler.UpdateNote(rr, req)

	if rr.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", rr.Code)
	}
}

func TestUpdateNoteHandler_InternalError(t *testing.T) {
	service := &fakeServiceInterface{
		updateErr: errors.New("database connection failed"),
	}

	handler := NewNoteHandler(service)

	req := httptest.NewRequest(http.MethodPut, "/notes/1", strings.NewReader(`{"title":"Title","content":"Content"}`))
	req.SetPathValue("id", "1")

	ctx := context.WithValue(req.Context(), auth.UserIDKey, "1")
	req = req.WithContext(ctx)

	rr := httptest.NewRecorder()
	handler.UpdateNote(rr, req)

	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", rr.Code)
	}
}

///////////////////////////////////////////
//DELETE NOTE TEST
//////////////////////////////////////////

func TestDeleteNoteHandler_Success(t *testing.T) {
	handler := NewNoteHandler(&fakeServiceInterface{})

	req := httptest.NewRequest(http.MethodDelete, "/notes/1", nil)
	req.SetPathValue("id", "1")

	ctx := context.WithValue(req.Context(), auth.UserIDKey, "1")
	req = req.WithContext(ctx)

	rr := httptest.NewRecorder()
	handler.DeleteNote(rr, req)

	if rr.Code != http.StatusNoContent {
		t.Fatalf("expected 204, got %d: %s", rr.Code, rr.Body.String())
	}

	if rr.Body.Len() != 0 {
		t.Fatalf("expected empty response body, got %q", rr.Body.String())
	}
}

func TestDeleteNoteHandler_Unauthorized(t *testing.T) {
	handler := NewNoteHandler(&fakeServiceInterface{})

	req := httptest.NewRequest(http.MethodDelete, "/notes/1", nil)
	req.SetPathValue("id", "1")

	rr := httptest.NewRecorder()
	handler.DeleteNote(rr, req)

	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rr.Code)
	}
}

func TestDeleteNoteHandler_InvalidID(t *testing.T) {
	handler := NewNoteHandler(&fakeServiceInterface{})

	req := httptest.NewRequest(http.MethodDelete, "/notes/abc", nil)
	req.SetPathValue("id", "abc")

	ctx := context.WithValue(req.Context(), auth.UserIDKey, "1")
	req = req.WithContext(ctx)

	rr := httptest.NewRecorder()
	handler.DeleteNote(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rr.Code)
	}
}

func TestDeleteNoteHandler_NotFound(t *testing.T) {
	service := &fakeServiceInterface{
		deleteErr: ErrNoteNotFound,
	}

	handler := NewNoteHandler(service)

	req := httptest.NewRequest(http.MethodDelete, "/notes/1", nil)
	req.SetPathValue("id", "1")

	ctx := context.WithValue(req.Context(), auth.UserIDKey, "1")
	req = req.WithContext(ctx)

	rr := httptest.NewRecorder()
	handler.DeleteNote(rr, req)

	if rr.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", rr.Code)
	}
}

func TestDeleteNoteHandler_InternalError(t *testing.T) {
	service := &fakeServiceInterface{
		deleteErr: errors.New("database connection failed"),
	}

	handler := NewNoteHandler(service)

	req := httptest.NewRequest(http.MethodDelete, "/notes/1", nil)
	req.SetPathValue("id", "1")

	ctx := context.WithValue(req.Context(), auth.UserIDKey, "1")
	req = req.WithContext(ctx)

	rr := httptest.NewRecorder()
	handler.DeleteNote(rr, req)

	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", rr.Code)
	}
}

//go test -run TestGetNoteByIDHandler_InternalError -v
