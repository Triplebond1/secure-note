package apperror

import (
	"fmt"
)

type Code string

const (
	CodeInvalidInput Code = "INVALID_INPUT"
	CodeNotFound     Code = "NOT_FOUND"
	CodeUnauthorized Code = "UNAUTHORIZED"
	CodeForbidden    Code = "FORBIDDEN"
	CodeInternal     Code = "INTERNAL"
	CodeUnavailable  Code = "UNAVAILABLE"
)

type AppError struct {
	Code    Code
	Message string
	Err     error
}

func (e *AppError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %v", e.Message, e.Err)
	}

	return e.Message
}

func (e *AppError) Unwrap() error {
	return e.Err
}

func New(code Code, message string) *AppError {
	return &AppError{
		Code:    code,
		Message: message,
	}
}

func Wrap(code Code, message string, err error) *AppError {
	if err == nil {
		return New(code, message)
	}

	return &AppError{
		Code:    code,
		Message: message,
		Err:     err,
	}
}

// type ErrorResponse struct {
// 	Error string `json:"error"`
// }

// func handleError(
// 	w http.ResponseWriter,
// 	r *http.Request,
// 	err error,
// 	logger *slog.Logger,
// ) {
// 	var appErr *apperror.AppError

// 	if !errors.As(err, &appErr) {
// 		appErr = apperror.Wrap(
// 			apperror.CodeInternal,
// 			"internal server error",
// 			err,
// 		)
// 	}

// 	status := statusFromCode(appErr.Code)

// 	// Log only unexpected application failures.
// 	if appErr.Code == apperror.CodeInternal ||
// 		appErr.Code == apperror.CodeUnavailable {

// 		attrs := []any{
// 			slog.String("error", err.Error()),
// 			slog.String("error_code", string(appErr.Code)),
// 		}

// 		if requestID, ok := middleware.GetRequestID(r.Context()); ok {
// 			attrs = append(attrs, slog.String("request_id", requestID))
// 		}

// 		logger.ErrorContext(r.Context(), "request failed", attrs...)
// 	}

// 	w.Header().Set("Content-Type", "application/json")
// 	w.WriteHeader(status)

// 	_ = json.NewEncoder(w).Encode(ErrorResponse{
// 		Error: appErr.Message,
// 	})
// }

// func statusFromCode(code apperror.Code) int {
// 	switch code {
// 	case apperror.CodeInvalidInput:
// 		return http.StatusBadRequest
// 	case apperror.CodeNotFound:
// 		return http.StatusNotFound
// 	case apperror.CodeUnauthorized:
// 		return http.StatusUnauthorized
// 	case apperror.CodeForbidden:
// 		return http.StatusForbidden
// 	case apperror.CodeUnavailable:
// 		return http.StatusServiceUnavailable
// 	default:
// 		return http.StatusInternalServerError
// 	}
// }

// type AppHandler func(
// 	w http.ResponseWriter,
// 	r *http.Request,
// ) error

// func NewAppHandler(
// 	handler AppHandler,
// 	logger *slog.Logger,
// ) http.Handler {
// 	if logger == nil {
// 		panic("logger cannot be nil")
// 	}

// 	return http.HandlerFunc(func(
// 		w http.ResponseWriter,
// 		r *http.Request,
// 	) {
// 		if err := handler(w, r); err != nil {
// 			handleError(w, r, err, logger)
// 		}
// 	})
// }

// mux.Handle(
// 	"POST /notes",
// 	NewAppHandler(
// 		noteHandler.CreateNote,
// 		logger,
// 	),
// )

// func (s *NoteService) CreateNote(
// 	ctx context.Context,
// 	userID int64,
// 	title, content string,
// ) (Note, error) {

// 	if userID <= 0 {
// 		return Note{}, apperror.New(
// 			apperror.CodeInvalidInput,
// 			"invalid user ID",
// 		)
// 	}

// 	if strings.TrimSpace(title) == "" {
// 		return Note{}, apperror.New(
// 			apperror.CodeInvalidInput,
// 			"title cannot be empty",
// 		)
// 	}

// 	if utf8.RuneCountInString(title) > 200 {
// 		return Note{}, apperror.New(
// 			apperror.CodeInvalidInput,
// 			"title cannot exceed 200 characters",
// 		)
// 	}

// 	if strings.TrimSpace(content) == "" {
// 		return Note{}, apperror.New(
// 			apperror.CodeInvalidInput,
// 			"content cannot be empty",
// 		)
// 	}

// 	if utf8.RuneCountInString(content) > 50000 {
// 		return Note{}, apperror.New(
// 			apperror.CodeInvalidInput,
// 			"content cannot exceed 50000 characters",
// 		)
// 	}

// 	note, err := s.repo.CreateNote(ctx, userID, title, content)
// 	if err != nil {
// 		return Note{}, apperror.Wrap(
// 			apperror.CodeInternal,
// 			"could not create note",
// 			err,
// 		)
// 	}

// 	return note, nil
// }

// func (h *NoteHandler) CreateNote(
// 	w http.ResponseWriter,
// 	r *http.Request,
// ) error {
// 	userID, err := h.getUserID(r)
// 	if err != nil {
// 		return apperror.New(
// 			apperror.CodeUnauthorized,
// 			"unauthorized",
// 		)
// 	}

// 	var req CreateNoteRequest

// 	if err := DecodeJSON(w, r, &req); err != nil {
// 		return apperror.New(
// 			apperror.CodeInvalidInput,
// 			"invalid request body",
// 		)
// 	}

// 	note, err := h.service.CreateNote(
// 		r.Context(),
// 		userID,
// 		req.Title,
// 		req.Content,
// 	)
// 	if err != nil {
// 		return err
// 	}

// 	// Encode before committing the HTTP response.
// 	var buf bytes.Buffer

// 	if err := json.NewEncoder(&buf).Encode(note); err != nil {
// 		return apperror.Wrap(
// 			apperror.CodeInternal,
// 			"could not encode response",
// 			err,
// 		)
// 	}

// 	w.Header().Set("Content-Type", "application/json")
// 	w.WriteHeader(http.StatusCreated)

// 	_, _ = w.Write(buf.Bytes())

// 	return nil
// }
