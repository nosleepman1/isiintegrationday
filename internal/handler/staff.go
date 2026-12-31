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
	fullName, err := domain.ValidatePersonName(body.FullName, "nom complet")
	if err != nil {
		mapDomainError(w, err)
		return
	}
	if !strings.Contains(body.Email, "@") || len(body.Password) < 8 || len(body.Password) > 72 || !body.Role.IsValid() {
		writeError(w, http.StatusBadRequest, "Email valide, rôle valide et mot de passe (8 à 72 caractères) requis")
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(body.Password), bcrypt.DefaultCost)
	if err != nil {
		mapDomainError(w, err)
		return
	}

	created, err := a.store.CreateStaff(r.Context(), domain.StaffUser{
		FullName:     fullName,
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
