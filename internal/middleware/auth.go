package middleware

import (
	"context"
	"net/http"
	"net/url"
	"strings"

	"isiintegrationday/internal/domain"
	"isiintegrationday/internal/repository"
)

const (
	SessionCookieName = "isi_admin_session"
	CSRFHeaderName    = "X-Requested-With"
	CSRFHeaderValue   = "ISI-Admin"
)

type contextKey string

const staffContextKey contextKey = "staffUser"

func StaffFromContext(ctx context.Context) (*domain.StaffUser, bool) {
	u, ok := ctx.Value(staffContextKey).(*domain.StaffUser)
	return u, ok
}

func isAllowedCSRF(r *http.Request, originSet map[string]struct{}) bool {
	if origin := strings.TrimSpace(r.Header.Get("Origin")); origin != "" {
		_, ok := originSet[origin]
		return ok
	}
	if ref := strings.TrimSpace(r.Header.Get("Referer")); ref != "" {
		if u, err := url.Parse(ref); err == nil && u.Scheme != "" && u.Host != "" {
			_, ok := originSet[u.Scheme+"://"+u.Host]
			return ok
		}
		return false
	}
	// If neither Origin nor Referer is present, require our non-simple custom header.
	return r.Header.Get(CSRFHeaderName) == CSRFHeaderValue
}

// RequireSameOrigin defends state-changing endpoints like logout against CSRF.
func RequireSameOrigin(allowedOrigins []string) func(http.Handler) http.Handler {
	originSet := make(map[string]struct{}, len(allowedOrigins))
	for _, o := range allowedOrigins {
		originSet[o] = struct{}{}
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodGet && r.Method != http.MethodHead && r.Method != http.MethodOptions {
				if !isAllowedCSRF(r, originSet) {
					w.Header().Set("Content-Type", "application/json; charset=utf-8")
					http.Error(w, `{"success":false,"error":"Origine ou en-tête de sécurité non autorisé"}`, http.StatusForbidden)
					return
				}
			}
			next.ServeHTTP(w, r)
		})
	}
}

// RequireAuth verifies the HttpOnly session cookie, Origin/Header CSRF check, and RBAC roles.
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
				if !isAllowedCSRF(r, originSet) {
					w.Header().Set("Content-Type", "application/json; charset=utf-8")
					http.Error(w, `{"success":false,"error":"Origine non autorisée"}`, http.StatusForbidden)
					return
				}
			}

			cookie, err := r.Cookie(SessionCookieName)
			if err != nil || strings.TrimSpace(cookie.Value) == "" {
				w.Header().Set("Content-Type", "application/json; charset=utf-8")
				http.Error(w, `{"success":false,"error":"Authentification requise"}`, http.StatusUnauthorized)
				return
			}

			user, err := store.GetStaffBySessionToken(r.Context(), cookie.Value)
			if err != nil {
				w.Header().Set("Content-Type", "application/json; charset=utf-8")
				http.Error(w, `{"success":false,"error":"Session expirée ou invalide"}`, http.StatusUnauthorized)
				return
			}

			if len(roleSet) > 0 {
				if _, ok := roleSet[user.Role]; !ok {
					w.Header().Set("Content-Type", "application/json; charset=utf-8")
					http.Error(w, `{"success":false,"error":"Permissions insuffisantes"}`, http.StatusForbidden)
					return
				}
			}

			ctx := context.WithValue(r.Context(), staffContextKey, user)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
