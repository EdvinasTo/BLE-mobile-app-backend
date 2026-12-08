package presence

import (
	"net/http"

	"nectere/internal/httpx"
	"nectere/internal/identity"
)

type Handler struct{ service *Service }

func NewHandler(service *Service) *Handler { return &Handler{service: service} }

func (h *Handler) Record(w http.ResponseWriter, r *http.Request) {
	principal, ok := identity.FromContext(r.Context())
	if !ok {
		httpx.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var input struct {
		BeaconTokens []string `json:"beaconTokens"`
	}
	if err := httpx.Decode(r, &input); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid body")
		return
	}

	if err := h.service.Record(r.Context(), principal.ID, input.BeaconTokens); err != nil {
		httpx.Error(w, http.StatusInternalServerError, "failed to record presence")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]string{"status": "recorded"})
}
