package handler

import (
	"net/http"
	"strings"

	"golang.org/x/crypto/bcrypt"
	"isiintegrationday/internal/domain"
	"isiintegrationday/internal/middleware"
)

func (a *API) handleListStaff(w http.ResponseWriter, r *http.Request) {
	staff, err := a.store.ListStaff(r.Context())
	if err != nil {
		mapDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"staff": staff})
}

func (a *API) handleCreateStaff(w http.ResponseWriter, r *http.Request) {
	var body struct {
		FullName string      `json:"fullName"`
		Email    string      `json:"email"`
		Phone    string      `json:"phone"`
		Role     domain.Role `json:"role"`
		Password string      `json:"password"`
	}
	if err := decodeJSON(r, &body); err != nil {
		mapDomainError(w, err)
		return
	}
	if len(strings.TrimSpace(body.FullName)) < 2 || !strings.Contains(body.Email, "@") || len(body.Password) < 8 || !body.Role.IsValid() {
		writeError(w, http.StatusBadRequest, "Nom, email valide, rôle valide et mot de passe (min 8 caractères) requis")
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(body.Password), bcrypt.DefaultCost)
	if err != nil {
		mapDomainError(w, err)
		return
	}

	created, err := a.store.CreateStaff(r.Context(), domain.StaffUser{
		FullName:     strings.TrimSpace(body.FullName),
		Email:        strings.TrimSpace(body.Email),
		Phone:        strings.TrimSpace(body.Phone),
		Role:         body.Role,
		PasswordHash: string(hash),
	})
	if err != nil {
		mapDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"user": created})
}

func (a *API) handleToggleStaffActive(w http.ResponseWriter, r *http.Request) {
	currentUser, _ := middleware.StaffFromContext(r.Context())
	targetID := r.PathValue("id")
	if targetID == currentUser.ID {
		writeError(w, http.StatusBadRequest, "Vous ne pouvez pas désactiver votre propre compte")
		return
	}
	var body struct {
		Active bool `json:"active"`
	}
	if err := decodeJSON(r, &body); err != nil {
		mapDomainError(w, err)
		return
	}
	if err := a.store.SetStaffActive(r.Context(), targetID, body.Active); err != nil {
		mapDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"updated": true})
}
