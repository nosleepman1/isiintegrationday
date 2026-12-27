package handler

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"isiintegrationday/internal/domain"
	"isiintegrationday/internal/middleware"
	"isiintegrationday/internal/repository"
)

type cashSaleInput struct {
	ParticipantID string `json:"participantId"`
	FirstName     string `json:"firstName"`
	LastName      string `json:"lastName"`
	Phone         string `json:"phone"`
	ClassCode     string `json:"classCode"`
	Amount        int    `json:"amount"`
	Note          string `json:"note"`
	PhotoFilename string `json:"-"`
}

func (a *API) parseCashSaleInput(r *http.Request) (cashSaleInput, error) {
	var in cashSaleInput
	if strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/form-data") {
		if err := r.ParseMultipartForm(maxUploadBytes + (1 << 20)); err != nil {
			return in, fmt.Errorf("%w: formulaire invalide", domain.ErrInvalidInput)
		}
		in.ParticipantID = strings.TrimSpace(r.FormValue("participantId"))
		in.FirstName = strings.TrimSpace(r.FormValue("firstName"))
		in.LastName = strings.TrimSpace(r.FormValue("lastName"))
		in.Phone = r.FormValue("phone")
		in.ClassCode = strings.TrimSpace(r.FormValue("classCode"))
		in.Note = strings.TrimSpace(r.FormValue("note"))
		if rawAmt := strings.TrimSpace(r.FormValue("amount")); rawAmt != "" {
			parsed, err := strconv.Atoi(rawAmt)
			if err != nil || parsed <= 0 {
				return in, fmt.Errorf("%w: montant invalide", domain.ErrInvalidInput)
			}
			in.Amount = parsed
		}
		if file, _, err := r.FormFile("photo"); err == nil {
			saved, saveErr := a.saveUploadedImage(r.Context(), file, "avatars")
			if saveErr != nil {
				return in, saveErr
			}
			in.PhotoFilename = saved
		}
		return in, nil
	}

	if err := decodeJSON(r, &in); err != nil {
		return in, err
	}
	in.ParticipantID = strings.TrimSpace(in.ParticipantID)
	in.FirstName = strings.TrimSpace(in.FirstName)
	in.LastName = strings.TrimSpace(in.LastName)
	in.ClassCode = strings.TrimSpace(in.ClassCode)
	in.Note = strings.TrimSpace(in.Note)
	return in, nil
}

func (a *API) handleRecordCashSale(w http.ResponseWriter, r *http.Request) {
	staff, _ := middleware.StaffFromContext(r.Context())
	settings, err := a.store.GetEventSettings(r.Context())
	if err != nil {
		mapDomainError(w, err)
		return
	}

	in, err := a.parseCashSaleInput(r)
	if err != nil {
		mapDomainError(w, err)
		return
	}
	if in.Amount <= 0 {
		in.Amount = settings.TicketPrice
	}

	participant, err := a.resolveCashParticipant(r, settings, in)
	if err != nil {
		mapDomainError(w, err)
		return
	}

	payment, ticket, err := a.store.RecordCashSale(r.Context(), participant.ID, in.Amount, in.Note, *staff)
	if err != nil {
		mapDomainError(w, err)
		return
	}

	a.notify(r.Context(), domain.Notification{
		Type:      "CASH_PAYMENT_RECORDED",
		Title:     "Paiement présentiel encaissé",
		Message:   fmt.Sprintf("%s a encaissé %d FCFA en espèces pour %s %s (%s) — Billet %s doté", staff.FullName, payment.Amount, participant.FirstName, participant.LastName, participant.ClassLabel, ticket.TicketCode),
		ActorID:   staff.ID,
		ActorName: staff.FullName,
	})

	writeJSON(w, http.StatusCreated, map[string]any{
		"payment":     payment,
		"ticket":      ticket,
		"participant": participant,
	})
}

func (a *API) resolveCashParticipant(r *http.Request, settings *domain.EventSettings, in cashSaleInput) (*domain.Participant, error) {
	if in.ParticipantID != "" {
		return a.store.FindParticipantByID(r.Context(), in.ParticipantID)
	}
	phone, err := domain.NormalizePhone(in.Phone)
	if err != nil {
		return nil, err
	}
	existing, err := a.store.FindParticipantByPhone(r.Context(), phone)
	if err != nil && !errors.Is(err, domain.ErrNotFound) {
		return nil, err
	}
	if existing != nil && (in.FirstName == "" || in.LastName == "") {
		return existing, nil
	}
	if len(in.FirstName) < 2 || len(in.LastName) < 2 {
		return nil, fmt.Errorf("%w: prénom et nom requis (min 2 caractères)", domain.ErrInvalidInput)
	}
	cls, err := a.resolveClass(settings.Classes, in.ClassCode)
	if err != nil {
		return nil, err
	}
	p, _, err := a.store.UpsertParticipant(r.Context(), repository.UpsertParticipantInput{
		FirstName:   in.FirstName,
		LastName:    in.LastName,
		Phone:       phone,
		ClassCode:   cls.Code,
		ClassLabel:  cls.Label,
		Level:       cls.Level,
		PhotoPath:   in.PhotoFilename,
		WantsTicket: true,
	})
	return p, err
}
