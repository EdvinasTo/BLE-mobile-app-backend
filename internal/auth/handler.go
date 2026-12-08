package auth

import (
	"errors"
	"net/http"
	"strings"
	"unicode/utf8"

	"nectere/internal/domain/user"
	"nectere/internal/httpx"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Email       string `json:"email"`
		Password    string `json:"password"`
		DisplayName string `json:"displayName"`
	}

	if err := httpx.Decode(r, &in); err != nil {
		httpx.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	email := normalizeEmail(in.Email)

	if email == "" {
		httpx.Error(w, http.StatusBadRequest, "Email is required")
		return
	}

	if !validEmail(email) {
		httpx.Error(w, http.StatusBadRequest, "Invalid email address")
		return
	}

	displayName := strings.TrimSpace(in.DisplayName)

	if displayName == "" {
		httpx.Error(w, http.StatusBadRequest, "Display name is required")
		return
	}

	if utf8.RuneCountInString(displayName) > 50 {
		httpx.Error(w, http.StatusBadRequest, "Display name must not exceed 50 characters")
		return
	}

	if in.Password == "" {
		httpx.Error(w, http.StatusBadRequest, "Password is required")
		return
	}

	if len(in.Password) > 72 {
		httpx.Error(w, http.StatusBadRequest, "Password must not exceed 72 bytes")
		return
	}

	if utf8.RuneCountInString(in.Password) < 8 {
		httpx.Error(w, http.StatusBadRequest, "Password must be at least 8 characters")
		return
	}

	u, tokens, err := h.service.Register(
		r.Context(),
		email,
		in.Password,
		displayName,
	)
	if err != nil {
		if errors.Is(err, user.ErrEmailExists) {
			httpx.Error(w, http.StatusConflict, "Email already exists")
		} else {
			httpx.Error(w, http.StatusInternalServerError, "Failed to register user")
		}
		return
	}

	httpx.JSON(w, http.StatusCreated, map[string]any{
		"token":        tokens.AccessToken,
		"refreshToken": tokens.RefreshToken,
		"userId":       u.ID,
		"beaconToken":  u.BeaconToken,
	})
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	if err := httpx.Decode(r, &in); err != nil {
		httpx.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	email := normalizeEmail(in.Email)

	if email == "" {
		httpx.Error(w, http.StatusBadRequest, "Email is required")
		return
	}

	if !validEmail(email) {
		httpx.Error(w, http.StatusBadRequest, "Invalid email address")
		return
	}

	if in.Password == "" {
		httpx.Error(w, http.StatusBadRequest, "Password is required")
		return
	}

	u, tokens, err := h.service.Login(r.Context(), email, in.Password)
	if err != nil {
		httpx.Error(w, http.StatusUnauthorized, "Invalid credentials")
		return
	}

	httpx.JSON(w, http.StatusOK, map[string]any{
		"token":        tokens.AccessToken,
		"refreshToken": tokens.RefreshToken,
		"userId":       u.ID,
		"beaconToken":  u.BeaconToken,
	})
}

// Refresh rotates a refresh token and returns a new access/refresh token pair.
func (h *Handler) Refresh(w http.ResponseWriter, r *http.Request) {
	var in struct {
		RefreshToken string `json:"refreshToken"`
	}
	if err := httpx.Decode(r, &in); err != nil || strings.TrimSpace(in.RefreshToken) == "" {
		httpx.Error(w, http.StatusBadRequest, "Refresh token is required")
		return
	}
	u, tokens, err := h.service.Refresh(r.Context(), in.RefreshToken)
	if err != nil {
		httpx.Error(w, http.StatusUnauthorized, "Invalid or expired refresh token")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{
		"token":        tokens.AccessToken,
		"refreshToken": tokens.RefreshToken,
		"userId":       u.ID,
		"beaconToken":  u.BeaconToken,
	})
}
