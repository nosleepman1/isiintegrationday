package handler

import (
	"io"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
)

func (a *API) handleServeAvatar(w http.ResponseWriter, r *http.Request) {
	a.streamStoredObject(w, r, "avatars", "public, max-age=86400, immutable")
}

func (a *API) handleServeProofAdmin(w http.ResponseWriter, r *http.Request) {
	a.streamStoredObject(w, r, "proofs", "private, max-age=3600")
}

func (a *API) streamStoredObject(w http.ResponseWriter, r *http.Request, subDir, cacheControl string) {
	filename := filepath.Base(r.PathValue("filename"))
	if filename == "." || filename == "/" || strings.Contains(filename, "..") {
		http.NotFound(w, r)
		return
	}

	obj, err := a.objects.Get(r.Context(), subDir+"/"+filename)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer obj.Body.Close()

	w.Header().Set("Content-Type", obj.ContentType)
	w.Header().Set("Cache-Control", cacheControl)
	w.Header().Set("Content-Disposition", "inline")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; sandbox")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	if obj.Size > 0 {
		w.Header().Set("Content-Length", strconv.FormatInt(obj.Size, 10))
	}
	_, _ = io.Copy(w, obj.Body)
}
