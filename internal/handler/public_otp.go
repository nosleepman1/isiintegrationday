package handler

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"isiintegrationday/internal/domain"
	"isiintegrationday/internal/repository"
)

const studentSessionCookieName = "isi_student_session"

const genericOTPSentMessage = "Si ce numéro est inscrit, un code de vérification à 6 chiffres vient d'être envoyé sur WhatsApp."

// handleRequestOTP validates a Senegal phone number, enforces strict DB cooldown/quotas,
// and dispatches a 6-digit OTP via Evolution API ONLY for existing participants (anti-ban + anti-enumeration).
func (a *API) handleRequestOTP(w http.ResponseWriter, r *http.Request) {
	if a.wa == nil || !a.wa.IsConfigured() {
		writeError(w, http.StatusServiceUnavailable, "La vérification WhatsApp n'est pas encore activée. Contactez le comité.")
		return
	}

	var body struct {
		Phone string `json:"phone"`
	}
	if err := decodeJSON(r, &body); err != nil {
		mapDomainError(w, err)
		return
	}

	phone, err := domain.NormalizePhone(body.Phone)
	if err != nil {
		mapDomainError(w, err)
		return
	}

	// Never send WhatsApp messages to unregistered numbers (blocks spam/ban attacks & enumeration).
	_, err = a.store.FindParticipantByPhone(r.Context(), phone)
	if errors.Is(err, domain.ErrNotFound) {
		writeJSON(w, http.StatusOK, map[string]any{
			"sent":            true,
			"normalizedPhone": phone,
			"cooldownSeconds": int(repository.OTPCooldown.Seconds()),
			"message":         genericOTPSentMessage,
		})
		return
	}
	if err != nil {
		mapDomainError(w, err)
		return
	}

	waitSec, quotaErr := a.store.CheckOTPQuota(r.Context(), phone)
	if quotaErr != nil {
		if errors.Is(quotaErr, repository.ErrOTPRateLimited) {
			w.Header().Set("Retry-After", fmt.Sprintf("%d", waitSec))
			writeError(w, http.StatusTooManyRequests, quotaErr.Error())
			return
		}
		mapDomainError(w, quotaErr)
		return
	}

	code, err := domain.GenerateOTP6()
	if err != nil {
		mapDomainError(w, err)
		return
	}

	otpID, err := a.store.SaveStudentOTP(r.Context(), phone, code)
	if err != nil {
		mapDomainError(w, err)
		return
	}

	msg := fmt.Sprintf(
		"🔐 *Journée d'Intégration ISI 2026*\n\nVotre code de vérification : *%s*\n\nValable 5 minutes. Ne partagez ce code avec personne.",
		code,
	)
	if sendErr := a.wa.SendText(r.Context(), domain.PhoneToWhatsAppDigits(phone), msg); sendErr != nil {
		a.store.DeleteOTPByID(r.Context(), otpID)
		log.Printf("whatsapp otp send error for %s: %v", phone, sendErr)
		writeError(w, http.StatusServiceUnavailable, "Impossible d'envoyer le code sur WhatsApp pour le moment. Réessayez dans quelques instants.")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"sent":            true,
		"normalizedPhone": phone,
		"cooldownSeconds": int(repository.OTPCooldown.Seconds()),
		"message":         genericOTPSentMessage,
	})
}

// handleVerifyOTP checks the 6-digit WhatsApp code, sets a 24h HttpOnly student session cookie,
// and returns the student's dossier + official QR ticket.
func (a *API) handleVerifyOTP(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Phone string `json:"phone"`
		Code  string `json:"code"`
	}
	if err := decodeJSON(r, &body); err != nil {
		mapDomainError(w, err)
		return
	}

	phone, err := domain.NormalizePhone(body.Phone)
	if err != nil {
		mapDomainError(w, err)
		return
	}
	code, err := domain.ValidateOTP6(body.Code)
	if err != nil {
		mapDomainError(w, err)
		return
	}

	if err := a.store.VerifyAndConsumeOTP(r.Context(), phone, code); err != nil {
		switch {
		case errors.Is(err, repository.ErrOTPMaxAttempts):
			writeError(w, http.StatusTooManyRequests, "Trop de tentatives erronées. Veuillez demander un nouveau code.")
		case errors.Is(err, repository.ErrOTPInvalid):
			writeError(w, http.StatusUnauthorized, "Code de vérification invalide ou expiré.")
		default:
			mapDomainError(w, err)
		}
		return
	}

	participant, err := a.store.FindParticipantByPhone(r.Context(), phone)
	if err != nil {
		mapDomainError(w, err)
		return
	}

	ttl := 24 * time.Hour
	token, err := a.store.CreateStudentSession(r.Context(), participant.ID, participant.Phone, ttl)
	if err != nil {
		mapDomainError(w, err)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     studentSessionCookieName,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		Secure:   a.cfg.CookieSecure,
		SameSite: a.cfg.CookieSameSite,
		MaxAge:   int(ttl.Seconds()),
	})

	a.writeStudentDossier(w, r, participant)
}

// handleGetStudentTicketMe returns the authenticated student's dossier from their HttpOnly session cookie.
func (a *API) handleGetStudentTicketMe(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie(studentSessionCookieName)
	if err != nil || strings.TrimSpace(cookie.Value) == "" {
		writeError(w, http.StatusUnauthorized, "Vérification WhatsApp requise")
		return
	}

	participant, err := a.store.GetParticipantByStudentSession(r.Context(), cookie.Value)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "Session expirée, veuillez vérifier votre numéro")
		return
	}

	w.Header().Set("Cache-Control", "no-store, private")
	a.writeStudentDossier(w, r, participant)
}

func (a *API) handleLogoutStudentTicket(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(studentSessionCookieName); err == nil && strings.TrimSpace(cookie.Value) != "" {
		_ = a.store.DeleteStudentSession(r.Context(), cookie.Value)
	}
	http.SetCookie(w, &http.Cookie{
		Name:     studentSessionCookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   a.cfg.CookieSecure,
		SameSite: a.cfg.CookieSameSite,
		MaxAge:   -1,
	})
	writeJSON(w, http.StatusOK, map[string]bool{"loggedOut": true})
}

func (a *API) writeStudentDossier(w http.ResponseWriter, r *http.Request, participant *domain.Participant) {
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
