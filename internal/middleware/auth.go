package middleware

import (
	"context"
	"net/http"
	"strings"

	"isiintegrationday/internal/domain"
	"isiintegrationday/internal/repository"
)

const SessionCookieName = "isi_admin_session"

type contextKey string

const staffContextKey contextKey = "staffUser"

func StaffFromContext(ctx context.Context) (*domain.StaffUser, bool) {
	u, ok := ctx.Value(staffContextKey).(*domain.StaffUser)
	return u, ok
}

// RequireAuth verifies the HttpOnly session cookie, Origin CSRF check, and RBAC roles.
func RequireAuth(store *repository.Store, allowedOrigins []string, roles ...domain.Role) func(http.Handler) http.Handler {
	originSet := make(map[string]struct{}, len(allowedOrigins))
	for _, o := range allowedOrigins {
		originSet[o] = struct{}{}
	}
	roleSet := make(map[domain.Role]struct{}, len(roles))
	for _, role := range roles {
		roleSet[role] = struct{}{}
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodGet && r.Method != http.MethodHead && r.Method != http.MethodOptions {
				if origin := r.Header.Get("Origin"); origin != "" {
					if _, ok := originSet[origin]; !ok {
						http.Error(w, `{"success":false,"error":"Origine non autorisée"}`, http.StatusForbidden)
						return
					}
				}
			}

			cookie, err := r.Cookie(SessionCookieName)
			if err != nil || strings.TrimSpace(cookie.Value) == "" {
				http.Error(w, `{"success":false,"error":"Authentification requise"}`, http.StatusUnauthorized)
				return
			}

			user, err := store.GetStaffBySessionToken(r.Context(), cookie.Value)
			if err != nil {
				http.Error(w, `{"success":false,"error":"Session expirée ou invalide"}`, http.StatusUnauthorized)
				return
			}

			if len(roleSet) > 0 {
				if _, ok := roleSet[user.Role]; !ok {
					http.Error(w, `{"success":false,"error":"Permissions insuffisantes"}`, http.StatusForbidden)
					return
				}
			}

			ctx := context.WithValue(r.Context(), staffContextKey, user)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
