package handler

import (
	"net/http"
	"path/filepath"
	"strings"
)

func (a *API) handleServeAvatar(w http.ResponseWriter, r *http.Request) {
	filename := filepath.Base(r.PathValue("filename"))
	if filename == "." || filename == "/" || strings.Contains(filename, "..") {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Cache-Control", "public, max-age=86400, immutable")
	http.ServeFile(w, r, filepath.Join(a.cfg.UploadDir, "avatars", filename))
}

func (a *API) handleServeProofAdmin(w http.ResponseWriter, r *http.Request) {
	filename := filepath.Base(r.PathValue("filename"))
	if filename == "." || filename == "/" || strings.Contains(filename, "..") {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Cache-Control", "private, max-age=3600")
	http.ServeFile(w, r, filepath.Join(a.cfg.UploadDir, "proofs", filename))
}
