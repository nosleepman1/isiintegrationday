package handler

import (
	"net/http"
	"time"

	"golang.org/x/crypto/bcrypt"
	"isiintegrationday/internal/middleware"
)

func (a *API) handleAdminLogin(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := decodeJSON(r, &body); err != nil {
		mapDomainError(w, err)
		return
	}

	user, err := a.store.FindStaffByEmail(r.Context(), body.Email)
	if err != nil || !user.Active {
		writeError(w, http.StatusUnauthorized, "Identifiants invalides")
		return
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(body.Password)); err != nil {
		writeError(w, http.StatusUnauthorized, "Identifiants invalides")
		return
	}

	ttl := 24 * time.Hour
	token, err := a.store.CreateSession(r.Context(), user.ID, ttl)
	if err != nil {
		mapDomainError(w, err)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     middleware.SessionCookieName,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		Secure:   a.cfg.CookieSecure,
		SameSite: a.cfg.CookieSameSite,
		MaxAge:   int(ttl.Seconds()),
	})

	user.PasswordHash = ""
	writeJSON(w, http.StatusOK, map[string]any{"user": user})
}

func (a *API) handleAdminLogout(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(middleware.SessionCookieName); err == nil && cookie.Value != "" {
		_ = a.store.DeleteSession(r.Context(), cookie.Value)
	}
	http.SetCookie(w, &http.Cookie{
		Name:     middleware.SessionCookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   a.cfg.CookieSecure,
		SameSite: a.cfg.CookieSameSite,
		MaxAge:   -1,
	})
	writeJSON(w, http.StatusOK, map[string]bool{"loggedOut": true})
}

func (a *API) handleAdminMe(w http.ResponseWriter, r *http.Request) {
	user, _ := middleware.StaffFromContext(r.Context())
	writeJSON(w, http.StatusOK, map[string]any{"user": user})
}
