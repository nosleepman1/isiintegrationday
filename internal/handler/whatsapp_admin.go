package handler

import "net/http"

func (a *API) handleWhatsAppStatus(w http.ResponseWriter, r *http.Request) {
	status, err := a.wa.ConnectionState(r.Context())
	if err != nil {
		mapDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, status)
}

func (a *API) handleWhatsAppConnect(w http.ResponseWriter, r *http.Request) {
	if a.wa == nil || !a.wa.IsConfigured() {
		writeError(w, http.StatusServiceUnavailable, "Evolution API n'est pas configurée sur le serveur")
		return
	}
	qr, err := a.wa.FetchConnectQR(r.Context())
	if err != nil {
		writeError(w, http.StatusBadGateway, "Impossible de récupérer le QR Code WhatsApp depuis Evolution API")
		return
	}
	writeJSON(w, http.StatusOK, qr)
}
