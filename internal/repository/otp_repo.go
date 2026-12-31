package repository

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"isiintegrationday/internal/domain"
)

const (
	OTPCooldown       = 90 * time.Second
	OTPMaxPerHour     = 3
	OTPMaxPerDay      = 5
	OTPTTL            = 5 * time.Minute
	OTPMaxVerifyTries = 5
)

var (
	ErrOTPRateLimited = errors.New("trop de codes demandés")
	ErrOTPInvalid     = errors.New("code invalide ou expiré")
	ErrOTPMaxAttempts = errors.New("trop de tentatives erronées")
)

func (s *Store) hashOTP(phone, code string) string {
	mac := hmac.New(sha256.New, []byte(s.qrSecret))
	mac.Write([]byte("OTP:" + phone + ":" + code))
	return hex.EncodeToString(mac.Sum(nil))
}

// CheckOTPQuota enforces per-phone cooldown (90s), hourly cap (3), and daily cap (5) in PostgreSQL.
func (s *Store) CheckOTPQuota(ctx context.Context, phone string) (int, error) {
	now := time.Now().UTC()

	var latestCreated sql.NullTime
	if err := s.db.QueryRowContext(ctx,
		`SELECT MAX(created_at) FROM student_otps WHERE phone = $1`,
		phone,
	).Scan(&latestCreated); err != nil {
		return 0, err
	}
	if latestCreated.Valid {
		elapsed := now.Sub(latestCreated.Time)
		if elapsed < OTPCooldown {
			waitSec := int((OTPCooldown - elapsed).Seconds()) + 1
			return waitSec, fmt.Errorf("%w: patientez %d secondes avant de redemander un code", ErrOTPRateLimited, waitSec)
		}
	}

	var countHour, countDay int
	if err := s.db.QueryRowContext(ctx, `
		SELECT
			COUNT(*) FILTER (WHERE created_at >= $2),
			COUNT(*) FILTER (WHERE created_at >= $3)
		FROM student_otps
		WHERE phone = $1
	`, phone, now.Add(-time.Hour), now.Add(-24*time.Hour)).Scan(&countHour, &countDay); err != nil {
		return 0, err
	}

	if countHour >= OTPMaxPerHour {
		return 600, fmt.Errorf("%w: limite atteinte (max %d codes par heure)", ErrOTPRateLimited, OTPMaxPerHour)
	}
	if countDay >= OTPMaxPerDay {
		return 3600, fmt.Errorf("%w: limite journalière atteinte (max %d codes par jour)", ErrOTPRateLimited, OTPMaxPerDay)
	}
	return 0, nil
}

// SaveStudentOTP revokes older pending OTPs for the phone and stores the HMAC-hashed 6-digit code.
func (s *Store) SaveStudentOTP(ctx context.Context, phone, code string) (string, error) {
	now := time.Now().UTC()
	id := domain.NewID()

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return "", err
	}
	defer func() { _ = tx.Rollback() }()

	_, _ = tx.ExecContext(ctx, `
		UPDATE student_otps SET consumed_at = $1
		WHERE phone = $2 AND consumed_at IS NULL
	`, now, phone)

	_, err = tx.ExecContext(ctx, `
		INSERT INTO student_otps (id, phone, code_hash, attempts, expires_at, created_at)
		VALUES ($1, $2, $3, 0, $4, $5)
	`, id, phone, s.hashOTP(phone, code), now.Add(OTPTTL), now)
	if err != nil {
		return "", fmt.Errorf("insert student otp: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return "", err
	}
	return id, nil
}

// DeleteOTPByID rolls back an OTP record if the WhatsApp gateway fails to deliver it.
func (s *Store) DeleteOTPByID(ctx context.Context, id string) {
	_, _ = s.db.ExecContext(ctx, `DELETE FROM student_otps WHERE id = $1`, id)
}

// VerifyAndConsumeOTP checks the 6-digit code with constant-time compare, attempt cap, and atomic consumption.
func (s *Store) VerifyAndConsumeOTP(ctx context.Context, phone, code string) error {
	now := time.Now().UTC()

	var (
		id        string
		codeHash  string
		attempts  int
		expiresAt time.Time
	)
	err := s.db.QueryRowContext(ctx, `
		SELECT id, code_hash, attempts, expires_at
		FROM student_otps
		WHERE phone = $1 AND consumed_at IS NULL
		ORDER BY created_at DESC
		LIMIT 1
	`, phone).Scan(&id, &codeHash, &attempts, &expiresAt)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrOTPInvalid
	}
	if err != nil {
		return err
	}
	if now.After(expiresAt) {
		_, _ = s.db.ExecContext(ctx, `UPDATE student_otps SET consumed_at = $1 WHERE id = $2`, now, id)
		return ErrOTPInvalid
	}
	if attempts >= OTPMaxVerifyTries {
		_, _ = s.db.ExecContext(ctx, `UPDATE student_otps SET consumed_at = $1 WHERE id = $2`, now, id)
		return ErrOTPMaxAttempts
	}

	expectedHash := s.hashOTP(phone, code)
	if !hmac.Equal([]byte(codeHash), []byte(expectedHash)) {
		nextAttempts := attempts + 1
		if nextAttempts >= OTPMaxVerifyTries {
			_, _ = s.db.ExecContext(ctx, `UPDATE student_otps SET attempts = $1, consumed_at = $2 WHERE id = $3`, nextAttempts, now, id)
			return ErrOTPMaxAttempts
		}
		_, _ = s.db.ExecContext(ctx, `UPDATE student_otps SET attempts = $1 WHERE id = $2`, nextAttempts, id)
		return ErrOTPInvalid
	}

	res, err := s.db.ExecContext(ctx, `
		UPDATE student_otps
		SET consumed_at = $1
		WHERE id = $2 AND consumed_at IS NULL
	`, now, id)
	if err != nil {
		return err
	}
	if rows, _ := res.RowsAffected(); rows != 1 {
		return ErrOTPInvalid
	}
	return nil
}

// CreateStudentSession creates a 24h HttpOnly session token for the verified student.
func (s *Store) CreateStudentSession(ctx context.Context, participantID, phone string, ttl time.Duration) (string, error) {
	rawToken := domain.NewID() + domain.NewID()
	now := time.Now().UTC()
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO student_sessions (token_hash, participant_id, phone, expires_at, created_at)
		VALUES ($1, $2, $3, $4, $5)
	`, hashToken(rawToken), participantID, phone, now.Add(ttl), now)
	if err != nil {
		return "", fmt.Errorf("create student session: %w", err)
	}
	return rawToken, nil
}

// GetParticipantByStudentSession resolves a student session cookie back to the participant.
func (s *Store) GetParticipantByStudentSession(ctx context.Context, rawToken string) (*domain.Participant, error) {
	var (
		participantID string
		expiresAt     time.Time
	)
	err := s.db.QueryRowContext(ctx, `
		SELECT participant_id, expires_at
		FROM student_sessions
		WHERE token_hash = $1
	`, hashToken(rawToken)).Scan(&participantID, &expiresAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrUnauthorized
	}
	if err != nil {
		return nil, err
	}
	if time.Now().UTC().After(expiresAt) {
		_ = s.DeleteStudentSession(ctx, rawToken)
		return nil, domain.ErrUnauthorized
	}
	return s.FindParticipantByID(ctx, participantID)
}

func (s *Store) DeleteStudentSession(ctx context.Context, rawToken string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM student_sessions WHERE token_hash = $1`, hashToken(rawToken))
	return err
}
