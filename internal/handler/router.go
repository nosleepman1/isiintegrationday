package handler

import (
	"net/http"
	"time"

	"isiintegrationday/internal/domain"
	"isiintegrationday/internal/middleware"
)

func (a *API) Routes() http.Handler {
	mux := http.NewServeMux()

	anyAdmin := middleware.RequireAuth(a.store, a.cfg.CORSOrigins, domain.RoleSuperAdmin, domain.RoleTreasurer, domain.RoleScanner)
	treasury := middleware.RequireAuth(a.store, a.cfg.CORSOrigins, domain.RoleSuperAdmin, domain.RoleTreasurer)
	superOnly := middleware.RequireAuth(a.store, a.cfg.CORSOrigins, domain.RoleSuperAdmin)
	sameOrigin := middleware.RequireSameOrigin(a.cfg.CORSOrigins)

	publicReadRL := middleware.NewRateLimiter(120, time.Minute)
	publicLookupRL := middleware.NewRateLimiter(30, time.Minute)
	publicWriteRL := middleware.NewRateLimiter(30, time.Minute)
	otpRequestRL := middleware.NewRateLimiter(100, 10*time.Minute)
	otpVerifyRL := middleware.NewRateLimiter(100, 10*time.Minute)
	authRL := middleware.NewRateLimiter(10, time.Minute)

	// Health & Public Media
	mux.HandleFunc("GET /api/v1/health", a.handleHealth)
	mux.Handle("GET /api/v1/media/avatars/{filename}", publicReadRL.Middleware(http.HandlerFunc(a.handleServeAvatar)))

	// Public Student Endpoints
	mux.Handle("GET /api/v1/public/event", publicReadRL.Middleware(http.HandlerFunc(a.handleGetPublicEvent)))
	mux.Handle("POST /api/v1/public/jyserai", publicWriteRL.Middleware(http.HandlerFunc(a.handleRegisterJySerai)))
	mux.Handle("GET /api/v1/public/check-phone", publicLookupRL.Middleware(http.HandlerFunc(a.handleCheckPhone)))
	mux.Handle("POST /api/v1/public/otp/request", otpRequestRL.Middleware(http.HandlerFunc(a.handleRequestOTP)))
	mux.Handle("POST /api/v1/public/otp/verify", otpVerifyRL.Middleware(http.HandlerFunc(a.handleVerifyOTP)))
	mux.Handle("GET /api/v1/public/ticket/me", publicReadRL.Middleware(http.HandlerFunc(a.handleGetStudentTicketMe)))
	mux.Handle("POST /api/v1/public/ticket/logout", publicReadRL.Middleware(http.HandlerFunc(a.handleLogoutStudentTicket)))
	mux.Handle("POST /api/v1/public/payments/wave", publicWriteRL.Middleware(http.HandlerFunc(a.handleSubmitWaveProof)))

	// Admin Authentication
	mux.Handle("POST /api/v1/admin/auth/login", authRL.Middleware(sameOrigin(http.HandlerFunc(a.handleAdminLogin))))
	mux.Handle("POST /api/v1/admin/auth/logout", sameOrigin(http.HandlerFunc(a.handleAdminLogout)))
	mux.Handle("GET /api/v1/admin/auth/me", anyAdmin(http.HandlerFunc(a.handleAdminMe)))

	// Live Notifications & SSE Stream
	mux.Handle("GET /api/v1/admin/notifications", anyAdmin(http.HandlerFunc(a.handleListNotifications)))
	mux.Handle("GET /api/v1/admin/events/stream", anyAdmin(http.HandlerFunc(a.handleSSEStream)))

	// Scanner Jour J
	mux.Handle("POST /api/v1/admin/scanner/scan", anyAdmin(http.HandlerFunc(a.handleScanTicket)))
	mux.Handle("GET /api/v1/admin/scanner/search", anyAdmin(http.HandlerFunc(a.handleScannerSearch)))
	mux.Handle("GET /api/v1/admin/scanner/stats", anyAdmin(http.HandlerFunc(a.handleScannerStats)))

	// Treasury, Wave Validation, Cash Counter & Stats
	mux.Handle("GET /api/v1/admin/stats", treasury(http.HandlerFunc(a.handleAdminStats)))
	mux.Handle("GET /api/v1/admin/participants", treasury(http.HandlerFunc(a.handleListParticipants)))
	mux.Handle("GET /api/v1/admin/participants/export.csv", treasury(http.HandlerFunc(a.handleExportParticipantsCSV)))
	mux.Handle("GET /api/v1/admin/participants/{id}/ticket", treasury(http.HandlerFunc(a.handleGetParticipantTicketAdmin)))
	mux.Handle("GET /api/v1/admin/payments", treasury(http.HandlerFunc(a.handleListPayments)))
	mux.Handle("POST /api/v1/admin/payments/{id}/approve", treasury(http.HandlerFunc(a.handleApproveWavePayment)))
	mux.Handle("POST /api/v1/admin/payments/{id}/reject", treasury(http.HandlerFunc(a.handleRejectWavePayment)))
	mux.Handle("POST /api/v1/admin/cash/sell", treasury(http.HandlerFunc(a.handleRecordCashSale)))
	mux.Handle("GET /api/v1/admin/media/proofs/{filename}", treasury(http.HandlerFunc(a.handleServeProofAdmin)))

	// Super Admin Only
	mux.Handle("PUT /api/v1/admin/settings", superOnly(http.HandlerFunc(a.handleUpdateSettings)))
	mux.Handle("GET /api/v1/admin/staff", superOnly(http.HandlerFunc(a.handleListStaff)))
	mux.Handle("POST /api/v1/admin/staff", superOnly(http.HandlerFunc(a.handleCreateStaff)))
	mux.Handle("PATCH /api/v1/admin/staff/{id}/active", superOnly(http.HandlerFunc(a.handleToggleStaffActive)))
	mux.Handle("GET /api/v1/admin/whatsapp/status", superOnly(http.HandlerFunc(a.handleWhatsAppStatus)))
	mux.Handle("POST /api/v1/admin/whatsapp/connect", superOnly(http.HandlerFunc(a.handleWhatsAppConnect)))

	return middleware.SecurityHeaders(middleware.CORS(a.cfg.CORSOrigins)(mux))
}
