package handler

import (
	"fmt"
	"net/http"
	"strings"

	"isiintegrationday/internal/domain"
	"isiintegrationday/internal/repository"
)

func (a *API) handleRegisterJySerai(w http.ResponseWriter, r *http.Request) {
	if err := limitMultipartRequest(w, r); err != nil {
		mapDomainError(w, err)
		return
	}

	firstName, err := domain.ValidatePersonName(r.FormValue("firstName"), "prénom")
	if err != nil {
		mapDomainError(w, err)
		return
	}
	lastName, err := domain.ValidatePersonName(r.FormValue("lastName"), "nom")
	if err != nil {
		mapDomainError(w, err)
		return
	}
	classCode := strings.TrimSpace(r.FormValue("classCode"))
	wantsTicket := strings.ToLower(strings.TrimSpace(r.FormValue("wantsTicket"))) != "false"

	phone, err := domain.NormalizePhone(r.FormValue("phone"))
	if err != nil {
		mapDomainError(w, err)
		return
	}

	settings, err := a.store.GetEventSettings(r.Context())
	if err != nil {
		mapDomainError(w, err)
		return
	}
	cls, err := a.resolveClass(settings.Classes, classCode)
	if err != nil {
		mapDomainError(w, err)
		return
	}

	var photoFilename string
	if file, _, fileErr := r.FormFile("photo"); fileErr == nil {
		saved, saveErr := a.saveUploadedImage(r.Context(), file, "avatars")
		if saveErr != nil {
			mapDomainError(w, saveErr)
			return
		}
		photoFilename = saved
	}

	participant, isNew, err := a.store.UpsertParticipant(r.Context(), repository.UpsertParticipantInput{
		FirstName:       firstName,
		LastName:        lastName,
		Phone:           phone,
		ClassCode:       cls.Code,
		ClassLabel:      cls.Label,
		Level:           cls.Level,
		PhotoPath:       photoFilename,
		PosterGenerated: true,
		WantsTicket:     wantsTicket,
	})
	if err != nil {
		mapDomainError(w, err)
		return
	}

	if isNew {
		a.notify(r.Context(), domain.Notification{
			Type:    "POSTER_CREATED",
			Title:   "Nouvelle affiche « J'y serai ! »",
			Message: fmt.Sprintf("%s %s (%s) a rejoint le mouvement", participant.FirstName, participant.LastName, participant.ClassLabel),
		})
	}

	interested, confirmed, _ := a.store.GetPublicCounts(r.Context())
	writeJSON(w, http.StatusCreated, map[string]any{
		"participant":     participant,
		"isNew":           isNew,
		"interestedCount": interested,
		"confirmedCount":  confirmed,
	})
}
