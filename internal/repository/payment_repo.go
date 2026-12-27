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

type WaveSubmissionInput struct {
	ParticipantID     string
	Amount            int
	WaveTransactionID string
	WavePayerPhone    string
	ProofPath         string
	Note              string
}

const paymentSelectSQL = `
	SELECT p.id, p.participant_id, pt.first_name || ' ' || pt.last_name, pt.phone, pt.class_label, pt.photo_path,
	       p.method, p.amount, p.status, COALESCE(p.wave_transaction_id, ''), COALESCE(p.wave_payer_phone, ''), p.proof_path,
	       p.note, p.rejection_reason,
	       COALESCE(p.recorded_by_id, ''), COALESCE(rec.full_name, ''),
	       COALESCE(p.reviewed_by_id, ''), COALESCE(rev.full_name, ''),
	       p.reviewed_at, p.created_at
	FROM payments p
	JOIN participants pt ON pt.id = p.participant_id
	LEFT JOIN staff_users rec ON rec.id = p.recorded_by_id
	LEFT JOIN staff_users rev ON rev.id = p.reviewed_by_id
`

func (s *Store) SubmitWavePayment(ctx context.Context, in WaveSubmissionInput) (*domain.Payment, error) {
	var existingTicket int
	if err := s.db.QueryRowContext(ctx,
		`SELECT COUNT(1) FROM tickets WHERE participant_id = $1 AND status IN ('VALID', 'USED')`,
		in.ParticipantID,
	).Scan(&existingTicket); err != nil {
		return nil, err
	}
	if existingTicket > 0 {
		return nil, fmt.Errorf("%w: vous possédez déjà un billet validé", domain.ErrConflict)
	}

	var pendingCount int
	if err := s.db.QueryRowContext(ctx,
		`SELECT COUNT(1) FROM payments WHERE participant_id = $1 AND status = 'PENDING'`,
		in.ParticipantID,
	).Scan(&pendingCount); err != nil {
		return nil, err
	}
	if pendingCount > 0 {
		return nil, fmt.Errorf("%w: une preuve de paiement est déjà en cours de vérification", domain.ErrConflict)
	}

	var txID sql.NullString
	if strings.TrimSpace(in.WaveTransactionID) != "" {
		txID = sql.NullString{String: strings.TrimSpace(in.WaveTransactionID), Valid: true}
	}

	id := domain.NewID()
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO payments (
			id, participant_id, method, amount, status,
			wave_transaction_id, wave_payer_phone, proof_path, note, created_at
		) VALUES ($1, $2, 'WAVE', $3, 'PENDING', $4, $5, $6, $7, $8)
	`, id, in.ParticipantID, in.Amount, txID, in.WavePayerPhone, in.ProofPath, in.Note, time.Now().UTC())
	if err != nil {
		if isUniqueViolation(err) {
			return nil, fmt.Errorf("%w: cet ID de transaction Wave a déjà été soumis", domain.ErrConflict)
		}
		return nil, fmt.Errorf("submit wave payment: %w", err)
	}
	return s.GetPaymentByID(ctx, id)
}

func (s *Store) GetPaymentByID(ctx context.Context, id string) (*domain.Payment, error) {
	return scanPayment(s.db.QueryRowContext(ctx, paymentSelectSQL+` WHERE p.id = $1`, id))
}

func (s *Store) GetLatestPaymentForParticipant(ctx context.Context, participantID string) (*domain.Payment, error) {
	var id string
	err := s.db.QueryRowContext(ctx,
		`SELECT id FROM payments WHERE participant_id = $1 ORDER BY created_at DESC LIMIT 1`,
		participantID,
	).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return s.GetPaymentByID(ctx, id)
}

func (s *Store) ListPayments(ctx context.Context, methodFilter, statusFilter, search string) ([]domain.Payment, error) {
	var sb strings.Builder
	sb.WriteString(paymentSelectSQL + ` WHERE 1=1`)

	args := make([]any, 0, 3)
	argIdx := 1
	if methodFilter != "" {
		sb.WriteString(fmt.Sprintf(` AND p.method = $%d`, argIdx))
		args = append(args, methodFilter)
		argIdx++
	}
	if statusFilter != "" {
		sb.WriteString(fmt.Sprintf(` AND p.status = $%d`, argIdx))
		args = append(args, statusFilter)
		argIdx++
	}
	if trimmed := strings.TrimSpace(search); trimmed != "" {
		like := "%" + trimmed + "%"
		sb.WriteString(fmt.Sprintf(
			` AND (pt.first_name ILIKE $%d OR pt.last_name ILIKE $%d OR pt.phone ILIKE $%d OR COALESCE(p.wave_payer_phone,'') ILIKE $%d OR COALESCE(p.wave_transaction_id,'') ILIKE $%d)`,
			argIdx, argIdx, argIdx, argIdx, argIdx,
		))
		args = append(args, like)
	}
	sb.WriteString(` ORDER BY p.created_at DESC LIMIT 300`)

	rows, err := s.db.QueryContext(ctx, sb.String(), args...)
	if err != nil {
		return nil, fmt.Errorf("list payments: %w", err)
	}
	defer rows.Close()

	items := make([]domain.Payment, 0)
	for rows.Next() {
		p, err := scanPayment(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, *p)
	}
	return items, rows.Err()
}

func scanPayment(row rowScanner) (*domain.Payment, error) {
	var (
		p          domain.Payment
		photoPath  string
		methodStr  string
		statusStr  string
		reviewedAt sql.NullTime
	)
	err := row.Scan(
		&p.ID, &p.ParticipantID, &p.ParticipantName, &p.ParticipantPhone, &p.ParticipantClass, &photoPath,
		&methodStr, &p.Amount, &statusStr, &p.WaveTransactionID, &p.WavePayerPhone, &p.ProofPath,
		&p.Note, &p.RejectionReason,
		&p.RecordedByID, &p.RecordedByName,
		&p.ReviewedByID, &p.ReviewedByName,
		&reviewedAt, &p.CreatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	p.Method = domain.PaymentMethod(methodStr)
	p.Status = domain.PaymentStatus(statusStr)
	if photoPath != "" {
		p.ParticipantPhotoURL = "/api/v1/media/avatars/" + photoPath
	}
	if p.ProofPath != "" {
		p.ProofURL = "/api/v1/admin/media/proofs/" + p.ProofPath
	}
	p.ReviewedAt = nullTimePtr(reviewedAt)
	return &p, nil
}
