package friendrequest

import (
	"net/http"
	"strings"

	"nectere/internal/httpx"
	"nectere/internal/identity"
)

type Handler struct{ service *Service }

func NewHandler(service *Service) *Handler { return &Handler{service: service} }
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	p, ok := identity.FromContext(r.Context())
	if !ok {
		httpx.Error(w, 401, "unauthorized")
		return
	}
	var in struct {
		Email            string `json:"email"`
		ConnectionTypeID string `json:"connectionTypeId"`
	}
	if httpx.Decode(r, &in) != nil || strings.TrimSpace(in.Email) == "" || strings.TrimSpace(in.ConnectionTypeID) == "" {
		httpx.Error(w, 400, "email and connectionTypeId are required")
		return
	}
	id, err := h.service.Create(r.Context(), p.ID, strings.ToLower(strings.TrimSpace(in.Email)), strings.TrimSpace(in.ConnectionTypeID))
	if err != nil {
		switch err {
		case ErrNotFound:
			httpx.Error(w, 404, "user with that email was not found")
		case ErrConflict:
			httpx.Error(w, 409, "users are already connected or a pending request exists")
		default:
			httpx.Error(w, 400, err.Error())
		}
		return
	}
	httpx.JSON(w, 201, map[string]string{"id": id, "status": "pending"})
}
func (h *Handler) Incoming(w http.ResponseWriter, r *http.Request) { h.list(w, r, "incoming") }
func (h *Handler) list(w http.ResponseWriter, r *http.Request, direction string) {
	p, ok := identity.FromContext(r.Context())
	if !ok {
		httpx.Error(w, 401, "unauthorized")
		return
	}
	items, err := h.service.List(r.Context(), p.ID, direction)
	if err != nil {
		httpx.Error(w, 500, "failed to list friend requests")
		return
	}
	httpx.JSON(w, 200, items)
}
func (h *Handler) Accept(w http.ResponseWriter, r *http.Request) {
	p, ok := identity.FromContext(r.Context())
	if !ok {
		httpx.Error(w, 401, "unauthorized")
		return
	}
	if err := h.service.Accept(r.Context(), r.PathValue("id"), p.ID); err != nil {
		h.respondError(w, err)
		return
	}
	httpx.JSON(w, 200, map[string]string{"status": "accepted"})
}
func (h *Handler) Reject(w http.ResponseWriter, r *http.Request) {
	p, ok := identity.FromContext(r.Context())
	if !ok {
		httpx.Error(w, 401, "unauthorized")
		return
	}
	if err := h.service.Reject(r.Context(), r.PathValue("id"), p.ID); err != nil {
		h.respondError(w, err)
		return
	}
	httpx.JSON(w, 200, map[string]string{"status": "rejected"})
}
func (h *Handler) respondError(w http.ResponseWriter, err error) {
	switch err {
	case ErrNotFound:
		httpx.Error(w, 404, "friend request not found")
	case ErrForbidden:
		httpx.Error(w, 403, "only the recipient can respond to this request")
	case ErrNotPending:
		httpx.Error(w, 409, "friend request is no longer pending")
	default:
		httpx.Error(w, 400, "failed to respond to friend request")
	}
}
