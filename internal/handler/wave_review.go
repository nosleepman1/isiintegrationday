package handler

import (
	"fmt"
	"net/http"
	"strings"

	"isiintegrationday/internal/domain"
	"isiintegrationday/internal/middleware"
)

func (a *API) handleListPayments(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	items, err := a.store.ListPayments(r.Context(), q.Get("method"), q.Get("status"), q.Get("search"))
	if err != nil {
		mapDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"payments": items})
}

func (a *API) handleApproveWavePayment(w http.ResponseWriter, r *http.Request) {
	staff, _ := middleware.StaffFromContext(r.Context())
	var body struct {
		WaveTransactionID string `json:"waveTransactionId"`
	}
	if r.Body != nil && r.ContentLength > 0 {
		if err := decodeJSON(r, &body); err != nil {
			mapDomainError(w, err)
			return
		}
	}
	var optionalTx string
	if strings.TrimSpace(body.WaveTransactionID) != "" {
		norm, err := domain.NormalizeWaveTxID(body.WaveTransactionID)
		if err != nil {
			mapDomainError(w, err)
			return
		}
		optionalTx = norm
	}

	payment, ticket, err := a.store.ApproveWavePayment(r.Context(), r.PathValue("id"), optionalTx, *staff)
	if err != nil {
		mapDomainError(w, err)
		return
	}

	ref := payment.WavePayerPhone
	if payment.WaveTransactionID != "" {
		ref = payment.WaveTransactionID
	}
	a.notify(r.Context(), domain.Notification{
		Type:      "WAVE_APPROVED",
		Title:     "Paiement Wave validé & billet doté",
		Message:   fmt.Sprintf("%s a validé Wave (%s) de %s (%d FCFA) — Billet %s", staff.FullName, ref, payment.ParticipantName, payment.Amount, ticket.TicketCode),
		ActorID:   staff.ID,
		ActorName: staff.FullName,
	})
	a.sendWhatsAppTicketReadyAsync(ticket.ParticipantPhone, ticket.ParticipantName, ticket.TicketCode)

	writeJSON(w, http.StatusOK, map[string]any{"payment": payment, "ticket": ticket})
}

func (a *API) handleRejectWavePayment(w http.ResponseWriter, r *http.Request) {
	staff, _ := middleware.StaffFromContext(r.Context())
	var body struct {
		Reason string `json:"reason"`
	}
	if err := decodeJSON(r, &body); err != nil {
		mapDomainError(w, err)
		return
	}
	reason := strings.TrimSpace(body.Reason)
	if reason == "" {
		reason = "ID de transaction introuvable ou montant incorrect"
	}

	payment, err := a.store.RejectWavePayment(r.Context(), r.PathValue("id"), reason, *staff)
	if err != nil {
		mapDomainError(w, err)
		return
	}

	a.notify(r.Context(), domain.Notification{
		Type:      "WAVE_REJECTED",
		Title:     "Preuve Wave rejetée",
		Message:   fmt.Sprintf("%s a rejeté la preuve %s de %s (%s)", staff.FullName, payment.WaveTransactionID, payment.ParticipantName, reason),
		ActorID:   staff.ID,
		ActorName: staff.FullName,
	})

	writeJSON(w, http.StatusOK, map[string]any{"payment": payment})
}
