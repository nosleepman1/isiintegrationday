package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestRateLimiterBlocksExcessRequests(t *testing.T) {
	rl := NewRateLimiter(2, time.Minute)
	h := rl.Middleware(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	for i := 0; i < 2; i++ {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.RemoteAddr = "192.0.2.1:1234"
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("request %d: got %d, want 200", i+1, rec.Code)
		}
	}

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.RemoteAddr = "192.0.2.1:1234"
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("3rd request: got %d, want 429", rec.Code)
	}
}

func TestCORSAndSecurityHeaders(t *testing.T) {
	h := SecurityHeaders(CORS([]string{"https://isiintegration.ambo-tech.com"})(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})))

	req := httptest.NewRequest(http.MethodOptions, "/api/v1/health", nil)
	req.Header.Set("Origin", "https://isiintegration.ambo-tech.com")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("preflight status = %d, want 204", rec.Code)
	}
	if rec.Header().Get("Access-Control-Allow-Origin") != "https://isiintegration.ambo-tech.com" {
		t.Fatal("missing CORS allow origin header")
	}
	if rec.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatal("missing X-Content-Type-Options header")
	}
	if rec.Header().Get("Content-Security-Policy") == "" {
		t.Fatal("missing Content-Security-Policy header")
	}
}

func TestRateLimiterIgnoresSpoofedLeftXFF(t *testing.T) {
	rl := NewRateLimiter(1, time.Minute)
	h := rl.Middleware(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req1 := httptest.NewRequest(http.MethodGet, "/", nil)
	req1.RemoteAddr = "127.0.0.1:4567"
	req1.Header.Set("X-Forwarded-For", "1.1.1.1, 198.51.100.42")
	rec1 := httptest.NewRecorder()
	h.ServeHTTP(rec1, req1)
	if rec1.Code != http.StatusOK {
		t.Fatalf("first req got %d, want 200", rec1.Code)
	}

	// Attacker rotates leftmost spoofed IP while rightmost real IP stays identical
	req2 := httptest.NewRequest(http.MethodGet, "/", nil)
	req2.RemoteAddr = "127.0.0.1:4568"
	req2.Header.Set("X-Forwarded-For", "2.2.2.2, 198.51.100.42")
	rec2 := httptest.NewRecorder()
	h.ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusTooManyRequests {
		t.Fatalf("second req with spoofed left XFF got %d, want 429", rec2.Code)
	}
}

func TestLoginGuardLockoutAndReset(t *testing.T) {
	g := NewLoginGuard(3, time.Minute)
	for i := 0; i < 3; i++ {
		if g.IsLocked("admin@isi-km.sn") {
			t.Fatalf("should not be locked before threshold (i=%d)", i)
		}
		g.RecordFailure("admin@isi-km.sn")
	}
	if !g.IsLocked("ADMIN@isi-km.sn") {
		t.Fatal("account should be locked after 3 failures")
	}
	g.Reset("admin@isi-km.sn")
	if g.IsLocked("admin@isi-km.sn") {
		t.Fatal("account should unlock after Reset")
	}
}

func TestRequireSameOriginBlocksUntrustedPOST(t *testing.T) {
	h := RequireSameOrigin([]string{"https://isiintegrationday-admin.vercel.app"})(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	// Evil origin blocked
	req1 := httptest.NewRequest(http.MethodPost, "/api/v1/admin/auth/logout", nil)
	req1.Header.Set("Origin", "https://evil.example")
	rec1 := httptest.NewRecorder()
	h.ServeHTTP(rec1, req1)
	if rec1.Code != http.StatusForbidden {
		t.Fatalf("evil origin got %d, want 403", rec1.Code)
	}

	// Missing Origin/Referer and missing custom header blocked
	req2 := httptest.NewRequest(http.MethodPost, "/api/v1/admin/auth/logout", nil)
	rec2 := httptest.NewRecorder()
	h.ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusForbidden {
		t.Fatalf("bare POST got %d, want 403", rec2.Code)
	}

	// Trusted origin allowed
	req3 := httptest.NewRequest(http.MethodPost, "/api/v1/admin/auth/logout", nil)
	req3.Header.Set("Origin", "https://isiintegrationday-admin.vercel.app")
	rec3 := httptest.NewRecorder()
	h.ServeHTTP(rec3, req3)
	if rec3.Code != http.StatusOK {
		t.Fatalf("trusted origin got %d, want 200", rec3.Code)
	}
}
