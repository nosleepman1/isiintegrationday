package handler

import (
	"context"
	"net/http"
	"time"
)

func (a *API) handleHealth(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	if err := a.store.Ping(ctx); err != nil {
		writeError(w, http.StatusServiceUnavailable, "PostgreSQL indisponible")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{
		"status":  "ok",
		"storage": a.cfg.StorageDriver,
	})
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
