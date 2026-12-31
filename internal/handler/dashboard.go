package handler

import (
	"encoding/csv"
	"net/http"
	"strconv"

	"isiintegrationday/internal/domain"
)

func (a *API) handleAdminStats(w http.ResponseWriter, r *http.Request) {
	stats, err := a.store.GetDashboardStats(r.Context())
	if err != nil {
		mapDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, stats)
}

func (a *API) handleListParticipants(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	list, err := a.store.ListParticipantOverviews(r.Context(), q.Get("search"), q.Get("level"), q.Get("status"))
	if err != nil {
		mapDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"participants": list})
}

func (a *API) handleGetParticipantTicketAdmin(w http.ResponseWriter, r *http.Request) {
	ticket, err := a.store.GetTicketByParticipantID(r.Context(), r.PathValue("id"))
	if err != nil {
		mapDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ticket": ticket})
}

func (a *API) handleExportParticipantsCSV(w http.ResponseWriter, r *http.Request) {
	list, err := a.store.ListParticipantOverviews(r.Context(), "", "", "")
	if err != nil {
		mapDomainError(w, err)
		return
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="isi-integration-2026-participants.csv"`)
	_, _ = w.Write([]byte{0xEF, 0xBB, 0xBF})

	writer := csv.NewWriter(w)
	writer.Comma = ';'
	_ = writer.Write([]string{
		"Code Inscription", "Prénom", "Nom", "Téléphone", "Niveau", "Classe",
		"Affiche J'y serai", "Souhaite Ticket", "Statut Paiement", "Méthode",
		"Montant FCFA", "Code Billet", "Statut Billet", "Date Inscription",
	})
	for _, p := range list {
		_ = writer.Write([]string{
			domain.SanitizeCSVCell(p.RegistrationCode),
			domain.SanitizeCSVCell(p.FirstName),
			domain.SanitizeCSVCell(p.LastName),
			domain.SanitizeCSVCell(p.Phone),
			domain.SanitizeCSVCell(p.Level),
			domain.SanitizeCSVCell(p.ClassLabel),
			boolFR(p.PosterGenerated), boolFR(p.WantsTicket),
			domain.SanitizeCSVCell(p.PaymentStatus),
			domain.SanitizeCSVCell(p.PaymentMethod),
			strconv.Itoa(p.AmountPaid),
			domain.SanitizeCSVCell(p.TicketCode),
			domain.SanitizeCSVCell(p.TicketStatus),
			p.CreatedAt.Format("2006-01-02 15:04"),
		})
	}
	writer.Flush()
}

func boolFR(v bool) string {
	if v {
		return "Oui"
	}
	return "Non"
}
