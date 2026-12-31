package handler

import (
	"errors"
	"fmt"
	"net/http"
	"strings"

	"isiintegrationday/internal/domain"
	"isiintegrationday/internal/repository"
)

// handleCheckPhone reports only whether a phone already has a profile without leaking PII or tickets.
func (a *API) handleCheckPhone(w http.ResponseWriter, r *http.Request) {
	phone, err := domain.NormalizePhone(r.URL.Query().Get("phone"))
	if err != nil {
		mapDomainError(w, err)
		return
	}
	_, err = a.store.FindParticipantByPhone(r.Context(), phone)
	if errors.Is(err, domain.ErrNotFound) {
		writeJSON(w, http.StatusOK, map[string]bool{"registered": false})
		return
	}
	if err != nil {
		mapDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"registered": true})
}

func (a *API) handleSubmitWaveProof(w http.ResponseWriter, r *http.Request) {
	settings, err := a.store.GetEventSettings(r.Context())
	if err != nil {
		mapDomainError(w, err)
		return
	}
	if !settings.TicketingEnabled {
		mapDomainError(w, domain.ErrTicketingClosed)
		return
	}

	if err := limitMultipartRequest(w, r); err != nil {
		mapDomainError(w, err)
		return
	}

	phone, err := domain.NormalizePhone(r.FormValue("phone"))
	if err != nil {
		mapDomainError(w, err)
		return
	}

	payerPhone := phone
	if rawPayer := strings.TrimSpace(r.FormValue("wavePayerPhone")); rawPayer != "" {
		normalizedPayer, payerErr := domain.NormalizePhone(rawPayer)
		if payerErr != nil {
			mapDomainError(w, payerErr)
			return
		}
		payerPhone = normalizedPayer
	}

	var waveTxID string
	if rawTx := strings.TrimSpace(r.FormValue("waveTransactionId")); rawTx != "" {
		normalizedTx, txErr := domain.NormalizeWaveTxID(rawTx)
		if txErr != nil {
			mapDomainError(w, txErr)
			return
		}
		waveTxID = normalizedTx
	}

	proofFile, _, err := r.FormFile("proof")
	if err != nil {
		writeError(w, http.StatusBadRequest, "La capture d'écran du paiement Wave est obligatoire")
		return
	}

	participant, err := a.store.FindParticipantByPhone(r.Context(), phone)
	if errors.Is(err, domain.ErrNotFound) {
		firstName, fnErr := domain.ValidatePersonName(r.FormValue("firstName"), "prénom")
		if fnErr != nil {
			_ = proofFile.Close()
			mapDomainError(w, fnErr)
			return
		}
		lastName, lnErr := domain.ValidatePersonName(r.FormValue("lastName"), "nom")
		if lnErr != nil {
			_ = proofFile.Close()
			mapDomainError(w, lnErr)
			return
		}
		cls, clsErr := a.resolveClass(settings.Classes, r.FormValue("classCode"))
		if clsErr != nil {
			_ = proofFile.Close()
			mapDomainError(w, clsErr)
			return
		}
		participant, _, err = a.store.UpsertParticipant(r.Context(), repository.UpsertParticipantInput{
			FirstName:   firstName,
			LastName:    lastName,
			Phone:       phone,
			ClassCode:   cls.Code,
			ClassLabel:  cls.Label,
			Level:       cls.Level,
			WantsTicket: true,
		})
	}
	if err != nil {
		_ = proofFile.Close()
		mapDomainError(w, err)
		return
	}

	note := strings.TrimSpace(r.FormValue("note"))
	if len([]rune(note)) > 280 {
		note = string([]rune(note)[:280])
	}

	proofFilename, err := a.saveUploadedImage(r.Context(), proofFile, "proofs")
	if err != nil {
		mapDomainError(w, err)
		return
	}

	payment, err := a.store.SubmitWavePayment(r.Context(), repository.WaveSubmissionInput{
		ParticipantID:     participant.ID,
		Amount:            settings.PriceForLevel(participant.Level),
		WaveTransactionID: waveTxID,
		WavePayerPhone:    payerPhone,
		ProofPath:         proofFilename,
		Note:              note,
	})
	if err != nil {
		mapDomainError(w, err)
		return
	}

	refLabel := payerPhone
	if waveTxID != "" {
		refLabel = fmt.Sprintf("%s · TX %s", payerPhone, waveTxID)
	}
	a.notify(r.Context(), domain.Notification{
		Type:    "WAVE_SUBMITTED",
		Title:   "Preuve Wave à vérifier",
		Message: fmt.Sprintf("%s %s (%s) a soumis une capture Wave (%s · %d FCFA)", participant.FirstName, participant.LastName, participant.ClassLabel, refLabel, payment.Amount),
	})

	payment.ProofURL = ""
	payment.ProofPath = ""
	writeJSON(w, http.StatusCreated, map[string]any{
		"payment":     payment,
		"participant": participant,
	})
}
