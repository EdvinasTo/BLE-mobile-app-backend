package user

import (
	"net/http"
	"strings"

	"nectere/internal/httpx"
	"nectere/internal/identity"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	principal, ok := identity.FromContext(r.Context())
	if !ok {
		httpx.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	u, err := h.service.Me(r.Context(), principal.ID)
	if err != nil {
		httpx.Error(w, http.StatusNotFound, "user not found")
		return
	}

	httpx.JSON(w, http.StatusOK, map[string]any{
		"id":          u.ID,
		"email":       u.Email,
		"displayName": u.DisplayName,
		"isAdmin":     u.IsAdmin,
	})
}

func (h *Handler) UpdateProfile(w http.ResponseWriter, r *http.Request) {
	principal, ok := identity.FromContext(r.Context())
	if !ok {
		httpx.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	var in struct {
		DisplayName string `json:"displayName"`
	}
	if err := httpx.Decode(r, &in); err != nil || strings.TrimSpace(in.DisplayName) == "" {
		httpx.Error(w, http.StatusBadRequest, "displayName is required")
		return
	}
	u, err := h.service.UpdateDisplayName(r.Context(), principal.ID, strings.TrimSpace(in.DisplayName))
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "failed to update profile")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"id": u.ID, "email": u.Email, "displayName": u.DisplayName, "isAdmin": u.IsAdmin})
}
