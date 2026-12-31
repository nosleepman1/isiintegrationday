package repository

import (
	"context"
	"database/sql"
	"strings"
	"time"
)

// Store encapsulates PostgreSQL data access across all domain entities.
type Store struct {
	db       *sql.DB
	qrSecret string
}

func NewStore(db *sql.DB, qrSecret string) *Store {
	return &Store{db: db, qrSecret: qrSecret}
}

func (s *Store) Ping(ctx context.Context) error {
	return s.db.PingContext(ctx)
}

func (s *Store) PurgeExpiredSessions(ctx context.Context) error {
	if _, err := s.db.ExecContext(ctx, `DELETE FROM staff_sessions WHERE expires_at < NOW()`); err != nil {
		return err
	}
	if _, err := s.db.ExecContext(ctx, `DELETE FROM student_sessions WHERE expires_at < NOW()`); err != nil {
		return err
	}
	_, err := s.db.ExecContext(ctx, `DELETE FROM student_otps WHERE created_at < NOW() - INTERVAL '48 hours'`)
	return err
}

type rowScanner interface {
	Scan(dest ...any) error
}

func nullTimePtr(nt sql.NullTime) *time.Time {
	if !nt.Valid {
		return nil
	}
	t := nt.Time
	return &t
}

func isUniqueViolation(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return strings.Contains(msg, "23505") || strings.Contains(strings.ToLower(msg), "duplicate key")
}
