package auth

import (
	"net/http"
	"strings"

	"nectere/internal/httpx"
)

// Logout revokes the refresh token supplied by the client.
// This endpoint intentionally does not require an access token: logout must
// remain possible even when the access token has expired.
func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	var in struct {
		RefreshToken string `json:"refreshToken"`
	}

	if err := httpx.Decode(r, &in); err != nil || strings.TrimSpace(in.RefreshToken) == "" {
		httpx.Error(w, http.StatusBadRequest, "Refresh token is required")
		return
	}

	if err := h.service.Logout(r.Context(), in.RefreshToken); err != nil {
		httpx.Error(w, http.StatusInternalServerError, "Failed to log out")
		return
	}

	httpx.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
