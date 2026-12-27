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

const ticketSelectSQL = `
	SELECT t.id, t.ticket_code, t.qr_payload, t.participant_id, t.payment_id,
	       pay.method, pay.amount, t.status,
	       pt.first_name || ' ' || pt.last_name, pt.phone, pt.class_label, pt.level, pt.photo_path,
	       COALESCE(iss.full_name, ''), t.issued_at,
	       t.checked_in_at, COALESCE(t.checked_in_by_id, ''), COALESCE(chk.full_name, '')
	FROM tickets t
	JOIN participants pt ON pt.id = t.participant_id
	JOIN payments pay ON pay.id = t.payment_id
	LEFT JOIN staff_users iss ON iss.id = COALESCE(pay.recorded_by_id, pay.reviewed_by_id)
	LEFT JOIN staff_users chk ON chk.id = t.checked_in_by_id
`

func (s *Store) insertTicketTx(ctx context.Context, tx *sql.Tx, participantID, paymentID string, now time.Time) (string, error) {
	ticketID := domain.NewID()
	ticketCode := domain.NewShortCode("TKT")
	qrPayload := domain.SignQRPayload(ticketCode, s.qrSecret)
	_, err := tx.ExecContext(ctx, `
		INSERT INTO tickets (id, ticket_code, qr_payload, participant_id, payment_id, status, issued_at)
		VALUES ($1, $2, $3, $4, $5, 'VALID', $6)
	`, ticketID, ticketCode, qrPayload, participantID, paymentID, now)
	if err != nil {
		if isUniqueViolation(err) {
			return "", fmt.Errorf("%w: cet étudiant possède déjà un billet", domain.ErrConflict)
		}
		return "", fmt.Errorf("issue ticket: %w", err)
	}
	return ticketID, nil
}

func (s *Store) GetTicketByID(ctx context.Context, id string) (*domain.Ticket, error) {
	return scanTicket(s.db.QueryRowContext(ctx, ticketSelectSQL+` WHERE t.id = $1`, id))
}

func (s *Store) GetTicketByParticipantID(ctx context.Context, participantID string) (*domain.Ticket, error) {
	return scanTicket(s.db.QueryRowContext(ctx, ticketSelectSQL+` WHERE t.participant_id = $1`, participantID))
}

func (s *Store) GetTicketByCode(ctx context.Context, code string) (*domain.Ticket, error) {
	return scanTicket(s.db.QueryRowContext(ctx, ticketSelectSQL+` WHERE UPPER(t.ticket_code) = UPPER($1)`, strings.TrimSpace(code)))
}

// CheckInTicket atomically transitions VALID -> USED to block double scans even concurrently.
func (s *Store) CheckInTicket(ctx context.Context, ticketCode string, scanner domain.StaffUser) (*domain.Ticket, string, error) {
	res, err := s.db.ExecContext(ctx, `
		UPDATE tickets
		SET status = 'USED', checked_in_at = $1, checked_in_by_id = $2
		WHERE UPPER(ticket_code) = UPPER($3) AND status = 'VALID'
	`, time.Now().UTC(), scanner.ID, strings.TrimSpace(ticketCode))
	if err != nil {
		return nil, "INVALID", err
	}
	rows, _ := res.RowsAffected()

	ticket, lookupErr := s.GetTicketByCode(ctx, ticketCode)
	if errors.Is(lookupErr, domain.ErrNotFound) {
		return nil, "INVALID", nil
	}
	if lookupErr != nil {
		return nil, "INVALID", lookupErr
	}
	if rows == 1 {
		return ticket, "ALLOW", nil
	}
	if ticket.Status == domain.TicketUsed {
		return ticket, "ALREADY_USED", nil
	}
	return ticket, "INVALID", nil
}

func (s *Store) ListRecentCheckIns(ctx context.Context, limit int) ([]domain.Ticket, error) {
	if limit <= 0 || limit > 50 {
		limit = 20
	}
	rows, err := s.db.QueryContext(ctx, ticketSelectSQL+` WHERE t.status = 'USED' ORDER BY t.checked_in_at DESC LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanTicketRows(rows)
}

func (s *Store) SearchTicketsForScanner(ctx context.Context, queryStr string) ([]domain.Ticket, error) {
	like := "%" + strings.TrimSpace(queryStr) + "%"
	rows, err := s.db.QueryContext(ctx,
		ticketSelectSQL+` WHERE pt.first_name ILIKE $1 OR pt.last_name ILIKE $1 OR pt.phone ILIKE $1 OR t.ticket_code ILIKE $1 ORDER BY t.issued_at DESC LIMIT 25`,
		like,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanTicketRows(rows)
}

func scanTicketRows(rows *sql.Rows) ([]domain.Ticket, error) {
	list := make([]domain.Ticket, 0)
	for rows.Next() {
		t, err := scanTicket(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, *t)
	}
	return list, rows.Err()
}

func scanTicket(row rowScanner) (*domain.Ticket, error) {
	var (
		t           domain.Ticket
		methodStr   string
		statusStr   string
		photoPath   string
		checkedInAt sql.NullTime
	)
	err := row.Scan(
		&t.ID, &t.TicketCode, &t.QRPayload, &t.ParticipantID, &t.PaymentID,
		&methodStr, &t.Amount, &statusStr,
		&t.ParticipantName, &t.ParticipantPhone, &t.ParticipantClass, &t.ParticipantLevel, &photoPath,
		&t.IssuedByName, &t.IssuedAt,
		&checkedInAt, &t.CheckedInByID, &t.CheckedInByName,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	t.PaymentMethod = domain.PaymentMethod(methodStr)
	t.Status = domain.TicketStatus(statusStr)
	if photoPath != "" {
		t.ParticipantPhotoURL = "/api/v1/media/avatars/" + photoPath
	}
	t.CheckedInAt = nullTimePtr(checkedInAt)
	return &t, nil
}
