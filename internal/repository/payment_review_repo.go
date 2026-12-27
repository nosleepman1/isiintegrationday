package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"isiintegrationday/internal/domain"
)

func (s *Store) ApproveWavePayment(ctx context.Context, paymentID, optionalTxID string, reviewer domain.StaffUser) (*domain.Payment, *domain.Ticket, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, nil, err
	}
	defer func() { _ = tx.Rollback() }()

	var participantID, status string
	err = tx.QueryRowContext(ctx, `SELECT participant_id, status FROM payments WHERE id = $1 FOR UPDATE`, paymentID).
		Scan(&participantID, &status)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, nil, err
	}
	if status != string(domain.PaymentPending) {
		return nil, nil, domain.ErrPaymentNotPending
	}

	now := time.Now().UTC()
	var res sql.Result
	if trimmedTx := strings.TrimSpace(optionalTxID); trimmedTx != "" {
		res, err = tx.ExecContext(ctx, `
			UPDATE payments
			SET status = 'APPROVED', wave_transaction_id = $1, reviewed_by_id = $2, reviewed_at = $3
			WHERE id = $4 AND status = 'PENDING'
		`, trimmedTx, reviewer.ID, now, paymentID)
	} else {
		res, err = tx.ExecContext(ctx, `
			UPDATE payments SET status = 'APPROVED', reviewed_by_id = $1, reviewed_at = $2
			WHERE id = $3 AND status = 'PENDING'
		`, reviewer.ID, now, paymentID)
	}
	if err != nil {
		if isUniqueViolation(err) {
			return nil, nil, fmt.Errorf("%w: cet ID de transaction Wave est déjà associé à un autre paiement", domain.ErrConflict)
		}
		return nil, nil, err
	}
	if rows, _ := res.RowsAffected(); rows == 0 {
		return nil, nil, domain.ErrPaymentNotPending
	}

	ticketID, err := s.insertTicketTx(ctx, tx, participantID, paymentID, now)
	if err != nil {
		return nil, nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, nil, err
	}

	payment, err := s.GetPaymentByID(ctx, paymentID)
	if err != nil {
		return nil, nil, err
	}
	ticket, err := s.GetTicketByID(ctx, ticketID)
	return payment, ticket, err
}

func (s *Store) RejectWavePayment(ctx context.Context, paymentID, reason string, reviewer domain.StaffUser) (*domain.Payment, error) {
	res, err := s.db.ExecContext(ctx, `
		UPDATE payments
		SET status = 'REJECTED', rejection_reason = $1, reviewed_by_id = $2, reviewed_at = $3
		WHERE id = $4 AND status = 'PENDING'
	`, strings.TrimSpace(reason), reviewer.ID, time.Now().UTC(), paymentID)
	if err != nil {
		return nil, err
	}
	if rows, _ := res.RowsAffected(); rows == 0 {
		return nil, domain.ErrPaymentNotPending
	}
	return s.GetPaymentByID(ctx, paymentID)
}

func (s *Store) RecordCashSale(ctx context.Context, participantID string, amount int, note string, staff domain.StaffUser) (*domain.Payment, *domain.Ticket, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, nil, err
	}
	defer func() { _ = tx.Rollback() }()

	var existingTicket int
	if err := tx.QueryRowContext(ctx,
		`SELECT COUNT(1) FROM tickets WHERE participant_id = $1 AND status IN ('VALID', 'USED')`,
		participantID,
	).Scan(&existingTicket); err != nil {
		return nil, nil, err
	}
	if existingTicket > 0 {
		return nil, nil, fmt.Errorf("%w: cet étudiant possède déjà un billet actif", domain.ErrConflict)
	}

	now := time.Now().UTC()
	paymentID := domain.NewID()
	_, err = tx.ExecContext(ctx, `
		INSERT INTO payments (
			id, participant_id, method, amount, status,
			note, recorded_by_id, reviewed_by_id, reviewed_at, created_at
		) VALUES ($1, $2, 'CASH', $3, 'APPROVED', $4, $5, $6, $7, $8)
	`, paymentID, participantID, amount, strings.TrimSpace(note), staff.ID, staff.ID, now, now)
	if err != nil {
		return nil, nil, fmt.Errorf("insert cash payment: %w", err)
	}

	_, _ = tx.ExecContext(ctx, `
		UPDATE payments
		SET status = 'REJECTED', rejection_reason = 'Réglé en présentiel (Cash)', reviewed_by_id = $1, reviewed_at = $2
		WHERE participant_id = $3 AND status = 'PENDING'
	`, staff.ID, now, participantID)

	ticketID, err := s.insertTicketTx(ctx, tx, participantID, paymentID, now)
	if err != nil {
		return nil, nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, nil, err
	}

	payment, err := s.GetPaymentByID(ctx, paymentID)
	if err != nil {
		return nil, nil, err
	}
	ticket, err := s.GetTicketByID(ctx, ticketID)
	return payment, ticket, err
}
