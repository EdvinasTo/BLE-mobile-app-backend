package httpapi

import (
	"net/http"

	"nectere/docs"
	"nectere/internal/auth"
	"nectere/internal/domain/admin"
	"nectere/internal/domain/connection"
	"nectere/internal/domain/connectiontype"
	"nectere/internal/domain/friendrequest"
	"nectere/internal/domain/group"
	"nectere/internal/domain/groupfeature"
	"nectere/internal/domain/presence"
	"nectere/internal/domain/session"
	"nectere/internal/domain/stats"
	"nectere/internal/domain/user"
	"nectere/internal/httpx"
)

type RouterDeps struct {
	Secret         string
	Auth           *auth.Handler
	User           *user.Handler
	Connection     *connection.Handler
	FriendRequest  *friendrequest.Handler
	ConnectionType *connectiontype.Handler
	Group          *group.Handler
	GroupFeature   *groupfeature.Handler
	Session        *session.Handler
	Presence       *presence.Handler
	Stats          *stats.Handler
	Admin          *admin.Handler
}

func NewRouter(d RouterDeps) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /openapi.yaml", serveOpenAPI)
	mux.HandleFunc("GET /docs", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/docs/", http.StatusPermanentRedirect)
	})
	mux.HandleFunc("GET /docs/", serveSwaggerUI)

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		httpx.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("POST /api/auth/register", d.Auth.Register)
	mux.HandleFunc("POST /api/auth/login", d.Auth.Login)
	mux.HandleFunc("POST /api/auth/refresh", d.Auth.Refresh)
	mux.HandleFunc("POST /api/auth/logout", d.Auth.Logout)

	protected := func(handler http.HandlerFunc) http.Handler {
		return RequireAuth(d.Secret, handler)
	}

	mux.Handle("GET /api/me", protected(d.User.Me))
	mux.Handle("PATCH /api/me", protected(d.User.UpdateProfile))

	mux.Handle("GET /api/connections", protected(d.Connection.List))

	mux.Handle("POST /api/friend-requests", protected(d.FriendRequest.Create))
	mux.Handle("GET /api/friend-requests/incoming", protected(d.FriendRequest.Incoming))
	mux.Handle("POST /api/friend-requests/{id}/accept", protected(d.FriendRequest.Accept))
	mux.Handle("POST /api/friend-requests/{id}/reject", protected(d.FriendRequest.Reject))

	mux.Handle("GET /api/connection-types", protected(d.ConnectionType.List))

	mux.Handle("GET /api/groups", protected(d.Group.List))
	mux.Handle("POST /api/groups", protected(d.Group.Create))
	mux.Handle("POST /api/sessions", protected(d.Session.Create))
	mux.Handle("POST /api/presence", protected(d.Presence.Record))
	mux.Handle("GET /api/stats", protected(d.Stats.Get))
	mux.Handle("GET /api/stats/friends/{id}", protected(d.Stats.Friend))

	mux.Handle("GET /api/admin/users", protected(d.Admin.Users))
	mux.Handle("POST /api/admin/sessions", protected(d.Admin.CreateSession))
	mux.Handle("PATCH /api/admin/sessions/{id}", protected(d.Admin.UpdateSession))
	mux.Handle("DELETE /api/admin/sessions/{id}", protected(d.Admin.DeleteSession))

	// Group members and nicknames
	mux.Handle("GET /api/groups/members", protected(d.Group.Members))
	mux.Handle("POST /api/groups/members", protected(d.Group.AddMembers))
	mux.Handle("PATCH /api/groups/members/nickname", protected(d.Group.UpdateNickname))
	mux.Handle("DELETE /api/groups", protected(d.Group.Delete))
	mux.Handle("PATCH /api/groups", protected(d.Group.UpdateName))

	// Hierarchical group resource (Group -> Activities -> Availabilities)
	mux.Handle("GET /api/groups/{groupId}", protected(d.GroupFeature.GroupOverview))
	mux.Handle("GET /api/groups/{groupId}/members", protected(d.Group.Members))
	mux.Handle("POST /api/groups/{groupId}/members", protected(d.Group.AddMembers))
	mux.Handle("PATCH /api/groups/{groupId}", protected(d.Group.UpdateName))
	mux.Handle("DELETE /api/groups/{groupId}", protected(d.Group.Delete))

	// Group activities
	mux.Handle("GET /api/groups/{groupId}/activities", protected(d.GroupFeature.Activities))
	mux.Handle("POST /api/groups/{groupId}/activities", protected(d.GroupFeature.CreateActivity))
	mux.Handle("GET /api/activities/{id}", protected(d.GroupFeature.GetActivity))
	mux.Handle("PATCH /api/activities/{id}", protected(d.GroupFeature.UpdateActivity))
	mux.Handle("DELETE /api/activities/{id}", protected(d.GroupFeature.DeleteActivity))

	// Group availability
	mux.Handle("GET /api/groups/{groupId}/availability", protected(d.GroupFeature.ListAvailability)) // legacy compatibility
	mux.Handle("GET /api/groups/{groupId}/activities/{activityId}/availabilities", protected(d.GroupFeature.ListAvailability))
	mux.Handle("POST /api/groups/{groupId}/availability", protected(d.GroupFeature.CreateAvailability))
	mux.Handle("GET /api/availability/{id}", protected(d.GroupFeature.GetAvailability))
	mux.Handle("PATCH /api/availability/{id}", protected(d.GroupFeature.UpdateAvailability))
	mux.Handle("DELETE /api/availability/{id}", protected(d.GroupFeature.DeleteAvailability))

	// Admin session listing
	mux.Handle("GET /api/admin/sessions", protected(d.Admin.Sessions))

	return CORS(mux)
}

func serveOpenAPI(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/yaml; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(docs.OpenAPI)
}

func serveSwaggerUI(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/docs" && r.URL.Path != "/docs/" {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(docs.SwaggerUI)
}
