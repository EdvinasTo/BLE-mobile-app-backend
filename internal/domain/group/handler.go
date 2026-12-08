package group

import (
	"nectere/internal/httpx"
	"nectere/internal/identity"
	"net/http"
	"strings"
)

type Handler struct{ service *Service }

func NewHandler(s *Service) *Handler { return &Handler{service: s} }
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	p, ok := identity.FromContext(r.Context())
	if !ok {
		httpx.Error(w, 401, "unauthorized")
		return
	}
	v, e := h.service.List(r.Context(), p.ID)
	if e != nil {
		httpx.Error(w, 500, "failed to list groups")
		return
	}
	httpx.JSON(w, 200, v)
}
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	p, ok := identity.FromContext(r.Context())
	if !ok {
		httpx.Error(w, 401, "unauthorized")
		return
	}
	var in struct {
		Name      string   `json:"name"`
		MemberIDs []string `json:"memberIds"`
	}
	if httpx.Decode(r, &in) != nil || strings.TrimSpace(in.Name) == "" {
		httpx.Error(w, 400, "name is required")
		return
	}
	id, e := h.service.Create(r.Context(), p.ID, strings.TrimSpace(in.Name), in.MemberIDs)
	if e != nil {
		httpx.Error(w, 400, "failed to create group")
		return
	}
	httpx.JSON(w, 201, map[string]string{"id": id})
}
func (h *Handler) Members(w http.ResponseWriter, r *http.Request) {
	p, ok := identity.FromContext(r.Context())
	if !ok {
		httpx.Error(w, 401, "unauthorized")
		return
	}
	id := strings.TrimSpace(r.PathValue("groupId"))
	if id == "" {
		id = strings.TrimSpace(r.URL.Query().Get("groupId"))
	}
	if id == "" {
		httpx.Error(w, 400, "groupId is required")
		return
	}
	v, e := h.service.Members(r.Context(), p.ID, id)
	if e != nil {
		httpx.Error(w, 403, "unable to list group members")
		return
	}
	httpx.JSON(w, 200, v)
}
func (h *Handler) AddMembers(w http.ResponseWriter, r *http.Request) {
	p, ok := identity.FromContext(r.Context())
	if !ok {
		httpx.Error(w, 401, "unauthorized")
		return
	}
	var in struct {
		GroupID   string   `json:"groupId"`
		MemberIDs []string `json:"memberIds"`
	}
	if httpx.Decode(r, &in) != nil {
		httpx.Error(w, 400, "groupId is required")
		return
	}
	if in.GroupID == "" {
		in.GroupID = r.PathValue("groupId")
	}
	if in.GroupID == "" {
		httpx.Error(w, 400, "groupId is required")
		return
	}
	if e := h.service.AddMembers(r.Context(), p.ID, in.GroupID, in.MemberIDs); e != nil {
		httpx.Error(w, 403, "only the group owner can add members")
		return
	}
	httpx.JSON(w, 200, map[string]string{"status": "added"})
}
func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	p, ok := identity.FromContext(r.Context())
	if !ok {
		httpx.Error(w, 401, "unauthorized")
		return
	}
	id := r.PathValue("groupId")
	if id == "" {
		id = r.URL.Query().Get("id")
	}
	if id == "" {
		httpx.Error(w, 400, "id is required")
		return
	}
	if e := h.service.Delete(r.Context(), p.ID, id); e != nil {
		httpx.Error(w, 403, "only the group owner can delete the group")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
func (h *Handler) UpdateNickname(w http.ResponseWriter, r *http.Request) {
	p, ok := identity.FromContext(r.Context())
	if !ok {
		httpx.Error(w, 401, "unauthorized")
		return
	}
	var in struct {
		GroupID  string `json:"groupId"`
		MemberID string `json:"memberId"`
		Nickname string `json:"nickname"`
	}
	if httpx.Decode(r, &in) != nil || in.GroupID == "" || in.MemberID == "" {
		httpx.Error(w, 400, "groupId and memberId are required")
		return
	}
	if e := h.service.UpdateNickname(r.Context(), p.ID, in.GroupID, in.MemberID, strings.TrimSpace(in.Nickname)); e != nil {
		httpx.Error(w, 400, "failed to update nickname")
		return
	}
	httpx.JSON(w, 200, map[string]string{"status": "updated"})
}

func (h *Handler) UpdateName(w http.ResponseWriter, r *http.Request) {
	p, ok := identity.FromContext(r.Context())
	if !ok {
		httpx.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var in struct {
		GroupID string `json:"groupId"`
		Name    string `json:"name"`
	}
	if httpx.Decode(r, &in) != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if in.GroupID == "" {
		in.GroupID = r.PathValue("groupId")
	}
	in.GroupID = strings.TrimSpace(in.GroupID)
	in.Name = strings.TrimSpace(in.Name)
	if in.GroupID == "" || in.Name == "" {
		httpx.Error(w, http.StatusBadRequest, "groupId and name are required")
		return
	}
	if len([]rune(in.Name)) > 80 {
		httpx.Error(w, http.StatusBadRequest, "group name must be 80 characters or fewer")
		return
	}

	if err := h.service.UpdateName(r.Context(), p.ID, in.GroupID, in.Name); err != nil {
		httpx.Error(w, http.StatusForbidden, "only the group owner can rename the group")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]string{"status": "updated"})
}
