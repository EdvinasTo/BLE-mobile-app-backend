package session

import (
	"net/http"
	"time"

	"nectere/internal/httpx"
	"nectere/internal/identity"
)

type Handler struct{ service *Service }

func NewHandler(service *Service) *Handler { return &Handler{service: service} }

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	principal, ok := identity.FromContext(r.Context())
	if !ok {
		httpx.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	if !principal.Admin {
		httpx.Error(w, http.StatusForbidden, "admin access required")
		return
	}

	var input struct {
		StartedAt      string   `json:"startedAt"`
		EndedAt        string   `json:"endedAt"`
		ParticipantIDs []string `json:"participantIds"`
	}
	if err := httpx.Decode(r, &input); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid body")
		return
	}

	startedAt, startErr := time.Parse(time.RFC3339, input.StartedAt)
	endedAt, endErr := time.Parse(time.RFC3339, input.EndedAt)

	if startErr != nil || endErr != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid times; expected RFC3339")
		return
	}

	now := time.Now()

	if startedAt.After(now) || endedAt.After(now) {
		httpx.Error(
			w,
			http.StatusBadRequest,
			"session cannot be created with start or end times in the future",
		)
		return
	}

	if !endedAt.After(startedAt) {
		httpx.Error(
			w,
			http.StatusBadRequest,
			"endedAt must be after startedAt",
		)
		return
	}

	id, err := h.service.AdminCreate(
		r.Context(),
		input.ParticipantIDs,
		startedAt,
		endedAt,
	)
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "failed to create session")
		return
	}

	httpx.JSON(w, http.StatusCreated, map[string]string{
		"status": "created",
		"id":     id,
	})
}
