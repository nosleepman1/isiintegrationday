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

	publicRL := middleware.NewRateLimiter(120, time.Minute)
	authRL := middleware.NewRateLimiter(20, time.Minute)

	// Health & Public Media
	mux.HandleFunc("GET /api/v1/health", a.handleHealth)
	mux.HandleFunc("GET /api/v1/media/avatars/{filename}", a.handleServeAvatar)

	// Public Student Endpoints
	mux.Handle("GET /api/v1/public/event", publicRL.Middleware(http.HandlerFunc(a.handleGetPublicEvent)))
	mux.Handle("POST /api/v1/public/jyserai", publicRL.Middleware(http.HandlerFunc(a.handleRegisterJySerai)))
	mux.Handle("GET /api/v1/public/lookup", publicRL.Middleware(http.HandlerFunc(a.handleLookupByPhone)))
	mux.Handle("POST /api/v1/public/payments/wave", publicRL.Middleware(http.HandlerFunc(a.handleSubmitWaveProof)))

	// Admin Authentication
	mux.Handle("POST /api/v1/admin/auth/login", authRL.Middleware(http.HandlerFunc(a.handleAdminLogin)))
	mux.Handle("POST /api/v1/admin/auth/logout", http.HandlerFunc(a.handleAdminLogout))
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

	return middleware.SecurityHeaders(middleware.CORS(a.cfg.CORSOrigins)(mux))
}
