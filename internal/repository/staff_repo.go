package repository

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"isiintegrationday/internal/domain"
)

func hashToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

func (s *Store) FindStaffByEmail(ctx context.Context, email string) (*domain.StaffUser, error) {
	var (
		u       domain.StaffUser
		roleStr string
	)
	err := s.db.QueryRowContext(ctx, `
		SELECT id, full_name, email, phone, role, active, password_hash, created_at
		FROM staff_users WHERE LOWER(email) = LOWER($1)
	`, strings.TrimSpace(email)).Scan(
		&u.ID, &u.FullName, &u.Email, &u.Phone, &roleStr, &u.Active, &u.PasswordHash, &u.CreatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find staff by email: %w", err)
	}
	u.Role = domain.Role(roleStr)
	return &u, nil
}

func (s *Store) ListStaff(ctx context.Context) ([]domain.StaffUser, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, full_name, email, phone, role, active, created_at
		FROM staff_users ORDER BY created_at ASC
	`)
	if err != nil {
		return nil, fmt.Errorf("list staff: %w", err)
	}
	defer rows.Close()

	staff := make([]domain.StaffUser, 0)
	for rows.Next() {
		var (
			u       domain.StaffUser
			roleStr string
		)
		if err := rows.Scan(&u.ID, &u.FullName, &u.Email, &u.Phone, &roleStr, &u.Active, &u.CreatedAt); err != nil {
			return nil, err
		}
		u.Role = domain.Role(roleStr)
		staff = append(staff, u)
	}
	return staff, rows.Err()
}

func (s *Store) CreateStaff(ctx context.Context, u domain.StaffUser) (*domain.StaffUser, error) {
	u.ID = domain.NewID()
	u.CreatedAt = time.Now().UTC()
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO staff_users (id, full_name, email, phone, role, active, password_hash, created_at)
		VALUES ($1, $2, LOWER($3), $4, $5, TRUE, $6, $7)
	`, u.ID, u.FullName, strings.TrimSpace(u.Email), u.Phone, string(u.Role), u.PasswordHash, u.CreatedAt)
	if err != nil {
		if isUniqueViolation(err) {
			return nil, fmt.Errorf("%w: cet email est déjà utilisé", domain.ErrConflict)
		}
		return nil, fmt.Errorf("create staff: %w", err)
	}
	u.Active = true
	u.PasswordHash = ""
	return &u, nil
}

func (s *Store) SetStaffActive(ctx context.Context, id string, active bool) error {
	res, err := s.db.ExecContext(ctx, `UPDATE staff_users SET active = $1 WHERE id = $2`, active, id)
	if err != nil {
		return fmt.Errorf("set staff active: %w", err)
	}
	if affected, _ := res.RowsAffected(); affected == 0 {
		return domain.ErrNotFound
	}
	if !active {
		_, _ = s.db.ExecContext(ctx, `DELETE FROM staff_sessions WHERE staff_id = $1`, id)
	}
	return nil
}

func (s *Store) CreateSession(ctx context.Context, staffID string, ttl time.Duration) (string, error) {
	rawToken := domain.NewID() + domain.NewID()
	now := time.Now().UTC()
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO staff_sessions (token_hash, staff_id, expires_at, created_at)
		VALUES ($1, $2, $3, $4)
	`, hashToken(rawToken), staffID, now.Add(ttl), now)
	if err != nil {
		return "", fmt.Errorf("create session: %w", err)
	}
	return rawToken, nil
}

func (s *Store) GetStaffBySessionToken(ctx context.Context, rawToken string) (*domain.StaffUser, error) {
	var (
		u         domain.StaffUser
		roleStr   string
		expiresAt time.Time
	)
	err := s.db.QueryRowContext(ctx, `
		SELECT u.id, u.full_name, u.email, u.phone, u.role, u.active, u.created_at, ss.expires_at
		FROM staff_sessions ss
		JOIN staff_users u ON u.id = ss.staff_id
		WHERE ss.token_hash = $1
	`, hashToken(rawToken)).Scan(
		&u.ID, &u.FullName, &u.Email, &u.Phone, &roleStr, &u.Active, &u.CreatedAt, &expiresAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrUnauthorized
	}
	if err != nil {
		return nil, fmt.Errorf("get session: %w", err)
	}
	if !u.Active || time.Now().UTC().After(expiresAt) {
		_ = s.DeleteSession(ctx, rawToken)
		return nil, domain.ErrUnauthorized
	}
	u.Role = domain.Role(roleStr)
	return &u, nil
}

func (s *Store) DeleteSession(ctx context.Context, rawToken string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM staff_sessions WHERE token_hash = $1`, hashToken(rawToken))
	return err
}
