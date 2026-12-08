package stats

import (
	"net/http"
	"time"

	"nectere/internal/httpx"
	"nectere/internal/identity"
)

type Handler struct{ service *Service }

func NewHandler(service *Service) *Handler { return &Handler{service: service} }

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	principal, ok := identity.FromContext(r.Context())
	if !ok {
		httpx.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	total, err := h.service.TotalSeconds(r.Context(), principal.ID)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "failed to load stats")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"totalSeconds": total})
}

func (h *Handler) Friend(w http.ResponseWriter, r *http.Request) {
	principal, ok := identity.FromContext(r.Context())
	if !ok {
		httpx.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	friendID := r.PathValue("id")
	period := r.URL.Query().Get("period")
	if period != "week" && period != "month" && period != "all" {
		httpx.Error(w, http.StatusBadRequest, "period must be week, month, or all")
		return
	}
	total, err := h.service.PairSeconds(r.Context(), principal.ID, friendID, period, time.Now().UTC())
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "failed to load friend stats")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"userId": friendID, "period": period, "totalSeconds": total})
}
