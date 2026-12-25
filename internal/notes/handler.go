package notes

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/Triplebond1/secure-notes/internal/auth"
	"github.com/Triplebond1/secure-notes/internal/helpers"
)

type NoteServiceInterface interface {
	CreateNote(ctx context.Context, userID int64, title, content string) (Note, error)
	GetAllNotes(ctx context.Context, userID int64) ([]Note, error)
	GetNoteByID(
		ctx context.Context,
		noteID, userID int64,
	) (Note, error)
}

type NoteHandler struct {
	service NoteServiceInterface
}

func NewNoteHandler(service NoteServiceInterface) *NoteHandler {
	return &NoteHandler{
		service: service,
	}
}

func (h *NoteHandler) getUserID(r *http.Request) (int64, error) {
	userID, ok := auth.GetUserID(r.Context())
	if !ok || userID == "" {
		return 0, errors.New("unauthorized")
	}

	id, err := strconv.ParseInt(userID, 10, 64)
	if err != nil || id <= 0 {
		return 0, errors.New("unauthorized")
	}

	return id, nil
}

type CreateNoteRequest struct {
	Title   string `json:"title"`
	Content string `json:"content"`
}

func (h *NoteHandler) CreateNote(w http.ResponseWriter, r *http.Request) {
	userID, err := h.getUserID(r)

	if err != nil {
		http.Error(w, "unable to get user", http.StatusUnauthorized)
		return
	}

	var req CreateNoteRequest

	err = helpers.DecodeJSON(w, r, &req)

	if err != nil {
		http.Error(w, "unable to decode json", http.StatusBadRequest)
		return
	}

	note, err := h.service.CreateNote(r.Context(), userID, req.Title, req.Content)

	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidUserID),
			errors.Is(err, ErrInvalidTitle),
			errors.Is(err, ErrInvalidContent):
			http.Error(w, "invalid note data", http.StatusBadRequest)

		default:
			http.Error(w, "internal server error", http.StatusInternalServerError)
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	if err := json.NewEncoder(w).Encode(note); err != nil {

		return
	}
}

func (h *NoteHandler) GetAllNotes(w http.ResponseWriter, r *http.Request) {
	userID, err := h.getUserID(r)

	if err != nil {
		http.Error(w, "unable to get user", http.StatusUnauthorized)
		return
	}

	notes, err := h.service.GetAllNotes(r.Context(), userID)

	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidUserID):
			http.Error(w, "invalid note data", http.StatusBadRequest)

		default:
			http.Error(w, "internal server error", http.StatusInternalServerError)
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(w).Encode(notes); err != nil {

		return
	}
}

func (h *NoteHandler) GetNoteByID(w http.ResponseWriter, r *http.Request) {
	userID, err := h.getUserID(r)

	if err != nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	noteID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || noteID <= 0 {
		http.Error(w, "invalid note ID", http.StatusBadRequest)
		return
	}

	note, err := h.service.GetNoteByID(r.Context(), noteID, userID)
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidNoteID):
			http.Error(w, "invalid note ID", http.StatusBadRequest)
		case errors.Is(err, ErrNoteNotFound):
			http.Error(w, "note not found", http.StatusNotFound)
		default:
			http.Error(w, "unable to get note", http.StatusInternalServerError)
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(w).Encode(note); err != nil {

		return
	}
}
