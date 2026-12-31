package handler_test

import (
	"bytes"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"isiintegrationday/internal/config"
	"isiintegrationday/internal/database"
	"isiintegrationday/internal/handler"
	"isiintegrationday/internal/realtime"
	"isiintegrationday/internal/repository"
	"isiintegrationday/internal/storage"
)

func tinyPNG(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	img.Set(0, 0, color.RGBA{R: 19, G: 41, B: 75, A: 255})
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("encode png: %v", err)
	}
	return buf.Bytes()
}

func TestEndToEndPostgresFlow(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL not set; skipping PostgreSQL integration test")
	}

	cfg := config.Config{
		Port:              "0",
		DatabaseURL:       dsn,
		UploadDir:         filepath.Join(t.TempDir(), "uploads"),
		SessionSecret:     "test-session-secret",
		QRSecret:          "test-qr-secret",
		CORSOrigins:       []string{"http://localhost:5173", "http://localhost:5174"},
		CookieSecure:      false,
		CookieSameSite:    http.SameSiteLaxMode,
		DefaultAdminEmail: "admin@isi-km.sn",
		DefaultAdminPass:  "ISI2026Admin!",
		DefaultAdminName:  "Admin Test",
	}

	db, err := database.Open(cfg)
	if err != nil {
		t.Fatalf("open postgres: %v", err)
	}
	defer db.Close()

	// Clean transient tables before test run.
	_, _ = db.Exec(`TRUNCATE TABLE tickets, payments, participants, notifications, staff_sessions CASCADE`)

	objects, err := storage.NewLocalStore(cfg.UploadDir)
	if err != nil {
		t.Fatalf("new local store: %v", err)
	}
	store := repository.NewStore(db, cfg.QRSecret)
	hub := realtime.NewHub()
	srv := handler.NewAPI(cfg, store, objects, hub).Routes()

	// 1. Register via "J'y serai !"
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	_ = w.WriteField("firstName", "Amadou")
	_ = w.WriteField("lastName", "Diallo")
	_ = w.WriteField("phone", "77 123 45 67")
	_ = w.WriteField("classCode", "L3-GL")
	part, _ := w.CreateFormFile("photo", "avatar.png")
	_, _ = part.Write(tinyPNG(t))
	_ = w.Close()

	req := httptest.NewRequest(http.MethodPost, "/api/v1/public/jyserai", &buf)
	req.Header.Set("Content-Type", w.FormDataContentType())
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("jyserai failed: %d %s", rec.Code, rec.Body.String())
	}

	// 2. Submit Wave proof
	var pbuf bytes.Buffer
	pw := multipart.NewWriter(&pbuf)
	_ = pw.WriteField("phone", "771234567")
	_ = pw.WriteField("waveTransactionId", "T2026PG9988")
	pf, _ := pw.CreateFormFile("proof", "wave.png")
	_, _ = pf.Write(tinyPNG(t))
	_ = pw.Close()

	wReq := httptest.NewRequest(http.MethodPost, "/api/v1/public/payments/wave", &pbuf)
	wReq.Header.Set("Content-Type", pw.FormDataContentType())
	wRec := httptest.NewRecorder()
	srv.ServeHTTP(wRec, wReq)
	if wRec.Code != http.StatusCreated {
		t.Fatalf("wave submit failed: %d %s", wRec.Code, wRec.Body.String())
	}

	var waveOut struct {
		Data struct {
			Payment struct {
				ID string `json:"id"`
			} `json:"payment"`
		} `json:"data"`
	}
	_ = json.Unmarshal(wRec.Body.Bytes(), &waveOut)

	// 3. Admin login
	loginBody, _ := json.Marshal(map[string]string{"email": cfg.DefaultAdminEmail, "password": cfg.DefaultAdminPass})
	lReq := httptest.NewRequest(http.MethodPost, "/api/v1/admin/auth/login", bytes.NewReader(loginBody))
	lReq.Header.Set("Content-Type", "application/json")
	lReq.Header.Set("Origin", "http://localhost:5174")
	lRec := httptest.NewRecorder()
	srv.ServeHTTP(lRec, lReq)
	if lRec.Code != http.StatusOK {
		t.Fatalf("login failed: %d %s", lRec.Code, lRec.Body.String())
	}
	var sessionCookie *http.Cookie
	for _, c := range lRec.Result().Cookies() {
		if c.Name == "isi_admin_session" {
			sessionCookie = c
		}
	}
	if sessionCookie == nil {
		t.Fatal("missing session cookie")
	}

	// 4. Approve Wave -> generates QR ticket
	aReq := httptest.NewRequest(http.MethodPost, "/api/v1/admin/payments/"+waveOut.Data.Payment.ID+"/approve", nil)
	aReq.Header.Set("Origin", "http://localhost:5174")
	aReq.AddCookie(sessionCookie)
	aRec := httptest.NewRecorder()
	srv.ServeHTTP(aRec, aReq)
	if aRec.Code != http.StatusOK {
		t.Fatalf("approve failed: %d %s", aRec.Code, aRec.Body.String())
	}

	var approveOut struct {
		Data struct {
			Ticket struct {
				QRPayload string `json:"qrPayload"`
			} `json:"ticket"`
		} `json:"data"`
	}
	_ = json.Unmarshal(aRec.Body.Bytes(), &approveOut)

	// 5. Scan twice -> ALLOW then ALREADY_USED
	scan := func(payload string) string {
		b, _ := json.Marshal(map[string]string{"qrPayload": payload})
		r := httptest.NewRequest(http.MethodPost, "/api/v1/admin/scanner/scan", bytes.NewReader(b))
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Origin", "http://localhost:5174")
		r.AddCookie(sessionCookie)
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, r)
		var out struct {
			Data struct {
				Verdict string `json:"verdict"`
			} `json:"data"`
		}
		_ = json.Unmarshal(rec.Body.Bytes(), &out)
		return out.Data.Verdict
	}

	if v := scan(approveOut.Data.Ticket.QRPayload); v != "ALLOW" {
		t.Fatalf("1st scan = %q, want ALLOW", v)
	}
	if v := scan(approveOut.Data.Ticket.QRPayload); v != "ALREADY_USED" {
		t.Fatalf("2nd scan = %q, want ALREADY_USED", v)
	}
}
