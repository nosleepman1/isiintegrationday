package config

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"os"
	"strings"
)

// Config holds runtime configuration for the HTTP server.
type Config struct {
	Port              string
	DatabaseURL       string
	UploadDir         string
	SessionSecret     string
	QRSecret          string
	CORSOrigins       []string
	CookieSecure      bool
	CookieSameSite    http.SameSite
	DefaultAdminEmail string
	DefaultAdminPass  string
	DefaultAdminName  string
}

// Load reads environment variables with safe development defaults.
func Load() Config {
	sessionSecret := envOrDefault("SESSION_SECRET", "")
	if sessionSecret == "" {
		sessionSecret = randomHex(32)
	}

	cookieSecure := strings.EqualFold(envOrDefault("COOKIE_SECURE", "false"), "true")
	sameSite := parseSameSite(envOrDefault("COOKIE_SAMESITE", ""), cookieSecure)

	originsRaw := envOrDefault(
		"CORS_ORIGINS",
		"http://localhost:5173,http://localhost:5174,http://127.0.0.1:5173,http://127.0.0.1:5174",
	)
	var origins []string
	for _, o := range strings.Split(originsRaw, ",") {
		if trimmed := strings.TrimSpace(o); trimmed != "" {
			origins = append(origins, trimmed)
		}
	}

	return Config{
		Port:              envOrDefault("PORT", "8080"),
		DatabaseURL:       envOrDefault("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/isiintegrationday?sslmode=disable"),
		UploadDir:         envOrDefault("UPLOAD_DIR", "./uploads"),
		SessionSecret:     sessionSecret,
		QRSecret:          envOrDefault("QR_SECRET", "isi-km-2026-dev-qr-secret-change-in-prod"),
		CORSOrigins:       origins,
		CookieSecure:      cookieSecure,
		CookieSameSite:    sameSite,
		DefaultAdminEmail: envOrDefault("ADMIN_EMAIL", "admin@isi-km.sn"),
		DefaultAdminPass:  envOrDefault("ADMIN_PASSWORD", "ISI2026Admin!"),
		DefaultAdminName:  envOrDefault("ADMIN_NAME", "Président Comité ISI"),
	}
}

func parseSameSite(raw string, secure bool) http.SameSite {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "none":
		return http.SameSiteNoneMode
	case "strict":
		return http.SameSiteStrictMode
	case "lax":
		return http.SameSiteLaxMode
	default:
		if secure {
			return http.SameSiteNoneMode
		}
		return http.SameSiteLaxMode
	}
}

func envOrDefault(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func randomHex(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "fallback-dev-secret-change-me"
	}
	return hex.EncodeToString(b)
}
