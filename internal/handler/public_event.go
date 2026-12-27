package handler

import "net/http"

func (a *API) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (a *API) handleGetPublicEvent(w http.ResponseWriter, r *http.Request) {
	settings, err := a.store.GetEventSettings(r.Context())
	if err != nil {
		mapDomainError(w, err)
		return
	}
	interested, confirmed, err := a.store.GetPublicCounts(r.Context())
	if err != nil {
		mapDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"event":           settings,
		"interestedCount": interested,
		"confirmedCount":  confirmed,
	})
}
