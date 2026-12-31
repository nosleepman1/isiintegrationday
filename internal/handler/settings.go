package handler

import (
	"fmt"
	"net/http"
	"strings"

	"isiintegrationday/internal/domain"
	"isiintegrationday/internal/middleware"
)

func (a *API) handleUpdateSettings(w http.ResponseWriter, r *http.Request) {
	var body domain.EventSettings
	if err := decodeJSON(r, &body); err != nil {
		mapDomainError(w, err)
		return
	}
	if strings.TrimSpace(body.EventName) == "" || body.TicketPrice < 500 || body.TicketPrice > 100000 || body.TargetParticipants < 10 || body.TargetParticipants > 50000 {
		writeError(w, http.StatusBadRequest, "Nom d'événement, tarif (500–100000 FCFA) et objectif valides requis")
		return
	}
	safeWaveLink, err := domain.ValidateHTTPSURL(body.WavePaymentLink)
	if err != nil {
		mapDomainError(w, err)
		return
	}
	body.WavePaymentLink = safeWaveLink
	if len(body.Classes) == 0 {
		writeError(w, http.StatusBadRequest, "Au moins une classe/filière est requise")
		return
	}

	updated, err := a.store.UpdateEventSettings(r.Context(), body)
	if err != nil {
		mapDomainError(w, err)
		return
	}

	staff, _ := middleware.StaffFromContext(r.Context())
	a.notify(r.Context(), domain.Notification{
		Type:      "SETTINGS_UPDATED",
		Title:     "Paramètres mis à jour",
		Message:   fmt.Sprintf("%s a mis à jour la configuration (Tarif : %d FCFA)", staff.FullName, updated.TicketPrice),
		ActorID:   staff.ID,
		ActorName: staff.FullName,
	})
	writeJSON(w, http.StatusOK, map[string]any{"event": updated})
}
