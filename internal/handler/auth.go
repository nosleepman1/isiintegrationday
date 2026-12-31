package handler

import (
	"net/http"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
	"isiintegrationday/internal/middleware"
)

// dummyBcryptHash prevents email enumeration via timing difference when a user does not exist.
var dummyBcryptHash = []byte("$2a$10$7EqJtq98hPqEX7fNZaFWoOHi7G6tS1B4nQ0mP9uZ/8Q2aY5E6lF3W")

func (a *API) handleAdminLogin(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := decodeJSON(r, &body); err != nil {
		mapDomainError(w, err)
		return
	}

	email := strings.ToLower(strings.TrimSpace(body.Email))
	if a.loginGuard.IsLocked(email) {
		writeError(w, http.StatusTooManyRequests, "Trop de tentatives échouées. Compte temporairement verrouillé (15 min).")
		return
	}

	user, err := a.store.FindStaffByEmail(r.Context(), email)
	if err != nil || !user.Active {
		_ = bcrypt.CompareHashAndPassword(dummyBcryptHash, []byte(body.Password))
		a.loginGuard.RecordFailure(email)
		writeError(w, http.StatusUnauthorized, "Identifiants invalides")
		return
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(body.Password)); err != nil {
		a.loginGuard.RecordFailure(email)
		writeError(w, http.StatusUnauthorized, "Identifiants invalides")
		return
	}

	a.loginGuard.Reset(email)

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
