package handler

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"strings"

	"isiintegrationday/internal/config"
	"isiintegrationday/internal/domain"
	"isiintegrationday/internal/realtime"
	"isiintegrationday/internal/repository"
	"isiintegrationday/internal/storage"
)

const maxUploadBytes = 5 << 20 // 5 MB

type API struct {
	cfg     config.Config
	store   *repository.Store
	objects storage.ObjectStore
	hub     *realtime.Hub
}

func NewAPI(cfg config.Config, store *repository.Store, objects storage.ObjectStore, hub *realtime.Hub) *API {
	return &API{cfg: cfg, store: store, objects: objects, hub: hub}
}

type apiEnvelope struct {
	Success bool   `json:"success"`
	Data    any    `json:"data,omitempty"`
	Error   string `json:"error,omitempty"`
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(apiEnvelope{Success: true, Data: data})
}

func writeError(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(apiEnvelope{Success: false, Error: msg})
}

func mapDomainError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrInvalidInput):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, domain.ErrUnauthorized):
		writeError(w, http.StatusUnauthorized, "Authentification requise")
	case errors.Is(err, domain.ErrForbidden):
		writeError(w, http.StatusForbidden, "Accès refusé")
	case errors.Is(err, domain.ErrNotFound):
		writeError(w, http.StatusNotFound, "Élément introuvable")
	case errors.Is(err, domain.ErrConflict):
		writeError(w, http.StatusConflict, err.Error())
	case errors.Is(err, domain.ErrPaymentNotPending):
		writeError(w, http.StatusConflict, "Ce paiement a déjà été traité")
	case errors.Is(err, domain.ErrTicketingClosed):
		writeError(w, http.StatusForbidden, "La billetterie est temporairement fermée")
	default:
		writeError(w, http.StatusInternalServerError, "Erreur interne du serveur")
	}
}

func decodeJSON(r *http.Request, dst any) error {
	defer r.Body.Close()
	dec := json.NewDecoder(io.LimitReader(r.Body, 1<<20))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return fmt.Errorf("%w: corps JSON invalide", domain.ErrInvalidInput)
	}
	return nil
}

func (a *API) saveUploadedImage(ctx context.Context, file multipart.File, subDir string) (string, error) {
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, maxUploadBytes+1))
	if err != nil {
		return "", fmt.Errorf("read upload: %w", err)
	}
	if len(data) == 0 {
		return "", fmt.Errorf("%w: fichier vide", domain.ErrInvalidInput)
	}
	if len(data) > maxUploadBytes {
		return "", fmt.Errorf("%w: image trop volumineuse (max 5 Mo)", domain.ErrInvalidInput)
	}

	contentType := http.DetectContentType(data)
	var ext string
	switch contentType {
	case "image/jpeg":
		ext = ".jpg"
	case "image/png":
		ext = ".png"
	case "image/webp":
		ext = ".webp"
	default:
		return "", fmt.Errorf("%w: format non supporté (JPG, PNG ou WebP uniquement)", domain.ErrInvalidInput)
	}

	filename := domain.NewID() + ext
	key := subDir + "/" + filename
	if err := a.objects.Put(ctx, key, contentType, data); err != nil {
		return "", fmt.Errorf("store uploaded image: %w", err)
	}
	return filename, nil
}

func (a *API) resolveClass(classes []domain.ClassOption, code string) (domain.ClassOption, error) {
	trimmed := strings.TrimSpace(code)
	for _, c := range classes {
		if strings.EqualFold(c.Code, trimmed) {
			return c, nil
		}
	}
	return domain.ClassOption{}, fmt.Errorf("%w: classe/filière invalide", domain.ErrInvalidInput)
}

func (a *API) notify(ctx context.Context, n domain.Notification) {
	created, err := a.store.CreateNotification(ctx, n)
	if err == nil && created != nil {
		a.hub.Publish(*created)
	}
}
