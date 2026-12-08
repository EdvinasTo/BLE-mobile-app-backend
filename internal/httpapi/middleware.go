package httpapi

import (
	"nectere/internal/auth"
	"nectere/internal/httpx"
	"nectere/internal/identity"
	"net/http"
	"strings"
)

func RequireAuth(secret string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header := r.Header.Get("Authorization")
		if !strings.HasPrefix(header, "Bearer ") {
			httpx.Error(w, 401, "missing token")
			return
		}
		claims, e := auth.Verify(strings.TrimSpace(strings.TrimPrefix(header, "Bearer ")), secret)
		if e != nil {
			httpx.Error(w, 401, "invalid token")
			return
		}
		next.ServeHTTP(w, r.WithContext(identity.WithPrincipal(r.Context(), identity.Principal{ID: claims.UserID, Admin: claims.Admin})))
	})
}
func CORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, DELETE, OPTIONS")
		if r.Method == http.MethodOptions {
			w.WriteHeader(204)
			return
		}
		next.ServeHTTP(w, r)
	})
}
