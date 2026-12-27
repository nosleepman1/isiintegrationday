package handler

import (
	"fmt"
	"net/http"
	"strings"

	"isiintegrationday/internal/domain"
	"isiintegrationday/internal/middleware"
)

func (a *API) handleScanTicket(w http.ResponseWriter, r *http.Request) {
	staff, _ := middleware.StaffFromContext(r.Context())
	var body struct {
		QRPayload  string `json:"qrPayload"`
		TicketCode string `json:"ticketCode"`
	}
	if err := decodeJSON(r, &body); err != nil {
		mapDomainError(w, err)
		return
	}

	var ticketCode string
	switch {
	case strings.TrimSpace(body.QRPayload) != "":
		code, valid := domain.VerifyQRPayload(body.QRPayload, a.cfg.QRSecret)
		if !valid {
			writeJSON(w, http.StatusOK, map[string]any{
				"verdict": "INVALID",
				"message": "QR Code falsifié ou non reconnu par la plateforme ISI 2026",
			})
			return
		}
		ticketCode = code
	case strings.TrimSpace(body.TicketCode) != "":
		ticketCode = strings.ToUpper(strings.TrimSpace(body.TicketCode))
	default:
		writeError(w, http.StatusBadRequest, "QR payload ou code billet requis")
		return
	}

	ticket, verdict, err := a.store.CheckInTicket(r.Context(), ticketCode, *staff)
	if err != nil {
		mapDomainError(w, err)
		return
	}

	var message string
	switch verdict {
	case "ALLOW":
		message = fmt.Sprintf("Accès autorisé — Bienvenue %s", ticket.ParticipantName)
		a.notify(r.Context(), domain.Notification{
			Type:      "TICKET_CHECKED_IN",
			Title:     "Entrée validée au scan",
			Message:   fmt.Sprintf("%s (%s) scanné par %s", ticket.ParticipantName, ticket.ParticipantClass, staff.FullName),
			ActorID:   staff.ID,
			ActorName: staff.FullName,
		})
	case "ALREADY_USED":
		when := ""
		if ticket.CheckedInAt != nil {
			when = ticket.CheckedInAt.Local().Format("15:04:05")
		}
		message = fmt.Sprintf("DÉJÀ SCANNÉ à %s par %s — Accès refusé", when, ticket.CheckedInByName)
	default:
		message = "Billet introuvable, révoqué ou non confirmé"
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"verdict": verdict,
		"message": message,
		"ticket":  ticket,
	})
}

func (a *API) handleScannerSearch(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if len(q) < 2 {
		writeJSON(w, http.StatusOK, map[string]any{"tickets": []domain.Ticket{}})
		return
	}
	tickets, err := a.store.SearchTicketsForScanner(r.Context(), q)
	if err != nil {
		mapDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"tickets": tickets})
}

func (a *API) handleScannerStats(w http.ResponseWriter, r *http.Request) {
	stats, err := a.store.GetDashboardStats(r.Context())
	if err != nil {
		mapDomainError(w, err)
		return
	}
	recent, err := a.store.ListRecentCheckIns(r.Context(), 15)
	if err != nil {
		mapDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"confirmedTickets": stats.ConfirmedTickets,
		"checkedInTickets": stats.CheckedInTickets,
		"recentCheckIns":   recent,
	})
}
