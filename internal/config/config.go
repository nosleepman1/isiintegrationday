package config

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/http"
	"os"
	"strings"
)

// Config holds runtime configuration for the HTTP server, PostgreSQL, and Object Storage.
type Config struct {
	Port              string
	DatabaseURL       string
	StorageDriver     string // "s3" or "local"
	UploadDir         string
	S3Endpoint        string
	S3Region          string
	S3Bucket          string
	S3AccessKey       string
	S3SecretKey       string
	S3UsePathStyle    bool
	SessionSecret     string
	QRSecret          string
	CORSOrigins       []string
	CookieSecure      bool
	CookieSameSite    http.SameSite
	DefaultAdminEmail string
	DefaultAdminPass  string
	DefaultAdminName  string
	EvolutionAPIURL   string
	EvolutionAPIKey   string
	EvolutionInstance string
	StudentPortalURL  string
}

const DefaultDevQRSecret = "isi-km-2026-dev-qr-secret-change-in-prod"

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
		StorageDriver:     strings.ToLower(envOrDefault("STORAGE_DRIVER", "local")),
		UploadDir:         envOrDefault("UPLOAD_DIR", "./uploads"),
		S3Endpoint:        envOrDefault("S3_ENDPOINT", ""),
		S3Region:          envOrDefault("S3_REGION", "us-east-1"),
		S3Bucket:          envOrDefault("S3_BUCKET", "isiintegrationday"),
		S3AccessKey:       envOrDefault("S3_ACCESS_KEY", ""),
		S3SecretKey:       envOrDefault("S3_SECRET_KEY", ""),
		S3UsePathStyle:    strings.EqualFold(envOrDefault("S3_USE_PATH_STYLE", "true"), "true"),
		SessionSecret:     sessionSecret,
		QRSecret:          envOrDefault("QR_SECRET", DefaultDevQRSecret),
		CORSOrigins:       origins,
		CookieSecure:      cookieSecure,
		CookieSameSite:    sameSite,
		DefaultAdminEmail: envOrDefault("ADMIN_EMAIL", "admin@isi-km.sn"),
		DefaultAdminPass:  envOrDefault("ADMIN_PASSWORD", "ISI2026Admin!"),
		DefaultAdminName:  envOrDefault("ADMIN_NAME", "Président Comité ISI"),
		EvolutionAPIURL:   strings.TrimRight(envOrDefault("EVOLUTION_API_URL", ""), "/"),
		EvolutionAPIKey:   envOrDefault("EVOLUTION_API_KEY", ""),
		EvolutionInstance: envOrDefault("EVOLUTION_INSTANCE", "sama-waay"),
		StudentPortalURL:  strings.TrimRight(envOrDefault("STUDENT_PORTAL_URL", "https://isiintegrationday-student.vercel.app"), "/"),
	}
}

// Validate enforces strong secrets in production mode (COOKIE_SECURE=true).
func (c Config) Validate() error {
	if c.CookieSecure {
		if c.QRSecret == DefaultDevQRSecret || len(c.QRSecret) < 16 {
			return fmt.Errorf("QR_SECRET must be set to a strong secret (>= 16 chars) in production")
		}
	}
	return nil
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
