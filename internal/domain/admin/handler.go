package admin

import (
	"net/http"
	"strings"
	"time"

	"nectere/internal/httpx"
	"nectere/internal/identity"
)

type Handler struct{ service *Service }

func NewHandler(service *Service) *Handler { return &Handler{service: service} }

func (h *Handler) Users(w http.ResponseWriter, r *http.Request) {
	if !h.requireAdmin(w, r) {
		return
	}
	users, err := h.service.Users(r.Context())
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "failed to list users")
		return
	}

	out := make([]map[string]any, 0, len(users))
	for _, u := range users {
		out = append(out, map[string]any{"id": u.ID, "email": u.Email, "displayName": u.DisplayName, "createdAt": u.CreatedAt})
	}
	httpx.JSON(w, http.StatusOK, out)
}

func (h *Handler) CreateSession(w http.ResponseWriter, r *http.Request) {
	if !h.requireAdmin(w, r) {
		return
	}

	var input struct {
		UserID    string   `json:"userId"`
		UserIDs   []string `json:"userIds"`
		StartedAt string   `json:"startedAt"`
		EndedAt   string   `json:"endedAt"`
	}
	if err := httpx.Decode(r, &input); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid body")
		return
	}

	startedAt := strings.TrimSpace(input.StartedAt)
	endedAt := strings.TrimSpace(input.EndedAt)
	start, err := time.Parse(time.RFC3339, startedAt)
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid startedAt; expected RFC3339")
		return
	}
	end, err := time.Parse(time.RFC3339, endedAt)
	if err != nil || !end.After(start) {
		httpx.Error(w, http.StatusBadRequest, "invalid endedAt; it must be after startedAt")
		return
	}

	ids := input.UserIDs
	if len(ids) == 0 && strings.TrimSpace(input.UserID) != "" {
		ids = []string{input.UserID}
	}
	uniqueIDs := make([]string, 0, len(ids))
	seen := make(map[string]struct{})
	for _, id := range ids {
		id = strings.TrimSpace(id)
		if id == "" {
			continue
		}
		if _, exists := seen[id]; exists {
			continue
		}
		seen[id] = struct{}{}
		uniqueIDs = append(uniqueIDs, id)
	}
	if len(uniqueIDs) < 2 {
		httpx.Error(w, http.StatusBadRequest, "at least two unique participant IDs are required")
		return
	}

	if err := h.service.CreateAdminSession(r.Context(), uniqueIDs, start, end); err != nil {
		httpx.Error(w, http.StatusBadRequest, "failed to create shared session: "+err.Error())
		return
	}
	httpx.JSON(w, http.StatusCreated, map[string]string{"status": "created"})
}

func (h *Handler) UpdateSession(w http.ResponseWriter, r *http.Request) {
	if !h.requireAdmin(w, r) {
		return
	}

	id := strings.TrimSpace(r.PathValue("id"))
	if id == "" {
		httpx.Error(w, http.StatusBadRequest, "session id is required")
		return
	}

	var input struct {
		StartedAt string `json:"startedAt"`
		EndedAt   string `json:"endedAt"`
	}
	if err := httpx.Decode(r, &input); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid body")
		return
	}

	startedAt := strings.TrimSpace(input.StartedAt)
	endedAt := strings.TrimSpace(input.EndedAt)
	start, err := time.Parse(time.RFC3339, startedAt)
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid startedAt; expected RFC3339")
		return
	}
	end, err := time.Parse(time.RFC3339, endedAt)
	if err != nil || !end.After(start) {
		httpx.Error(w, http.StatusBadRequest, "invalid endedAt; it must be after startedAt")
		return
	}

	if err := h.service.SaveSession(r.Context(), id, startedAt, endedAt); err != nil {
		httpx.Error(w, http.StatusNotFound, "session not found or update failed")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]string{"status": "updated"})
}

func (h *Handler) DeleteSession(w http.ResponseWriter, r *http.Request) {
	if !h.requireAdmin(w, r) {
		return
	}

	id := strings.TrimSpace(r.PathValue("id"))
	if id == "" {
		httpx.Error(w, http.StatusBadRequest, "id is required")
		return
	}
	if err := h.service.DeleteSession(r.Context(), id); err != nil {
		httpx.Error(w, http.StatusBadRequest, "failed to delete session")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) Sessions(w http.ResponseWriter, r *http.Request) {
	if !h.requireAdmin(w, r) {
		return
	}

	items, err := h.service.Sessions(
		r.Context(),
		strings.TrimSpace(r.URL.Query().Get("email")),
		strings.TrimSpace(r.URL.Query().Get("date")),
	)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "failed to list sessions")
		return
	}

	out := make([]map[string]any, 0, len(items))
	for _, s := range items {
		out = append(out, map[string]any{
			"id":           s.ID,
			"participants": s.Participants,
			"startedAt":    s.StartedAt,
			"endedAt":      s.EndedAt,
			"source":       s.Source,
		})
	}

	httpx.JSON(w, http.StatusOK, out)
}

func (h *Handler) requireAdmin(w http.ResponseWriter, r *http.Request) bool {
	principal, ok := identity.FromContext(r.Context())
	if !ok {
		httpx.Error(w, http.StatusUnauthorized, "unauthorized")
		return false
	}
	if !principal.Admin {
		httpx.Error(w, http.StatusForbidden, "admin only")
		return false
	}
	return true
}
