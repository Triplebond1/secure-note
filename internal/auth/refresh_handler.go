package auth

import (
	"context"
	"encoding/json"
	"net/http"
	"time"
)

type RefreshServiceInterface interface {
	Refresh(ctx context.Context, token string) (RefreshResult, error)
}

type RefreshHandler struct {
	service RefreshServiceInterface
}

func NewRefreshHandler(service RefreshServiceInterface) *RefreshHandler {
	return &RefreshHandler{
		service: service,
	}
}

func (h *RefreshHandler) Refresh(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("refresh_token")
	if err != nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	result, err := h.service.Refresh(r.Context(), cookie.Value)
	if err != nil {
		http.SetCookie(w, &http.Cookie{
			Name:     "refresh_token",
			Value:    "",
			Path:     "/",
			HttpOnly: true,
			Secure:   true,
			SameSite: http.SameSiteStrictMode,
			MaxAge:   -1,
		})

		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "refresh_token",
		Value:    result.RefreshToken,
		Path:     "/",
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteStrictMode,
		Expires:  time.Now().Add(30 * 24 * time.Hour),
	})

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(map[string]string{
		"access_token": result.AccessToken,
	}); err != nil {
		return
	}

}
