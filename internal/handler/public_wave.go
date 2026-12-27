package handler

import (
	"errors"
	"fmt"
	"net/http"
	"strings"

	"isiintegrationday/internal/domain"
	"isiintegrationday/internal/repository"
)

func (a *API) handleLookupByPhone(w http.ResponseWriter, r *http.Request) {
	phone, err := domain.NormalizePhone(r.URL.Query().Get("phone"))
	if err != nil {
		mapDomainError(w, err)
		return
	}

	participant, err := a.store.FindParticipantByPhone(r.Context(), phone)
	if err != nil {
		mapDomainError(w, err)
		return
	}

	latestPayment, err := a.store.GetLatestPaymentForParticipant(r.Context(), participant.ID)
	if err != nil {
		mapDomainError(w, err)
		return
	}
	if latestPayment != nil {
		latestPayment.ProofURL = ""
		latestPayment.ProofPath = ""
	}

	ticket, err := a.store.GetTicketByParticipantID(r.Context(), participant.ID)
	if err != nil && !errors.Is(err, domain.ErrNotFound) {
		mapDomainError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"participant":   participant,
		"latestPayment": latestPayment,
		"ticket":        ticket,
	})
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

	if err := r.ParseMultipartForm(maxUploadBytes + (1 << 20)); err != nil {
		writeError(w, http.StatusBadRequest, "Formulaire invalide ou capture trop volumineuse (max 5 Mo)")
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
		firstName := strings.TrimSpace(r.FormValue("firstName"))
		lastName := strings.TrimSpace(r.FormValue("lastName"))
		if len(firstName) < 2 || len(lastName) < 2 {
			_ = proofFile.Close()
			writeError(w, http.StatusBadRequest, "Veuillez renseigner votre prénom, nom et classe")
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

	proofFilename, err := a.saveUploadedImage(r.Context(), proofFile, "proofs")
	if err != nil {
		mapDomainError(w, err)
		return
	}

	payment, err := a.store.SubmitWavePayment(r.Context(), repository.WaveSubmissionInput{
		ParticipantID:     participant.ID,
		Amount:            settings.TicketPrice,
		WaveTransactionID: waveTxID,
		WavePayerPhone:    payerPhone,
		ProofPath:         proofFilename,
		Note:              strings.TrimSpace(r.FormValue("note")),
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
