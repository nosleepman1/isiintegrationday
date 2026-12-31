package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"isiintegrationday/internal/domain"
)

type UpsertParticipantInput struct {
	FirstName       string
	LastName        string
	Phone           string
	ClassCode       string
	ClassLabel      string
	Level           string
	PhotoPath       string
	PosterGenerated bool
	WantsTicket     bool
}

// UpsertParticipant deduplicates students by normalized phone number.
func (s *Store) UpsertParticipant(ctx context.Context, in UpsertParticipantInput) (*domain.Participant, bool, error) {
	now := time.Now().UTC()

	existing, err := s.FindParticipantByPhone(ctx, in.Phone)
	if err != nil && !errors.Is(err, domain.ErrNotFound) {
		return nil, false, err
	}

	if existing != nil {
		// Prevent unauthenticated public overwrites of a participant who already holds a ticket or approved payment.
		var lockedCount int
		_ = s.db.QueryRowContext(ctx, `
			SELECT (
				SELECT COUNT(1) FROM tickets WHERE participant_id = $1 AND status IN ('VALID', 'USED')
			) + (
				SELECT COUNT(1) FROM payments WHERE participant_id = $1 AND status = 'APPROVED'
			)
		`, existing.ID).Scan(&lockedCount)

		posterGenerated := existing.PosterGenerated || in.PosterGenerated
		posterCount := existing.PosterCount
		if in.PosterGenerated {
			posterCount++
		}
		wantsTicket := existing.WantsTicket || in.WantsTicket

		if lockedCount > 0 {
			_, err := s.db.ExecContext(ctx, `
				UPDATE participants
				SET poster_generated = $1, poster_count = $2, wants_ticket = $3, updated_at = $4
				WHERE id = $5
			`, posterGenerated, posterCount, wantsTicket, now, existing.ID)
			if err != nil {
				return nil, false, fmt.Errorf("update locked participant poster count: %w", err)
			}
			updated, err := s.FindParticipantByPhone(ctx, in.Phone)
			return updated, false, err
		}

		photoPath := existing.PhotoPath
		if in.PhotoPath != "" {
			photoPath = in.PhotoPath
		}

		_, err := s.db.ExecContext(ctx, `
			UPDATE participants
			SET first_name = $1, last_name = $2, class_code = $3, class_label = $4, level = $5,
			    photo_path = $6, poster_generated = $7, poster_count = $8, wants_ticket = $9, updated_at = $10
			WHERE id = $11
		`, in.FirstName, in.LastName, in.ClassCode, in.ClassLabel, in.Level,
			photoPath, posterGenerated, posterCount, wantsTicket, now, existing.ID)
		if err != nil {
			return nil, false, fmt.Errorf("update participant: %w", err)
		}
		updated, err := s.FindParticipantByPhone(ctx, in.Phone)
		return updated, false, err
	}

	posterCount := 0
	if in.PosterGenerated {
		posterCount = 1
	}
	_, err = s.db.ExecContext(ctx, `
		INSERT INTO participants (
			id, registration_code, first_name, last_name, phone,
			class_code, class_label, level, photo_path,
			poster_generated, poster_count, wants_ticket, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
	`, domain.NewID(), domain.NewShortCode("ISI"), in.FirstName, in.LastName, in.Phone,
		in.ClassCode, in.ClassLabel, in.Level, in.PhotoPath,
		in.PosterGenerated, posterCount, in.WantsTicket, now, now)
	if err != nil {
		return nil, false, fmt.Errorf("insert participant: %w", err)
	}
	created, err := s.FindParticipantByPhone(ctx, in.Phone)
	return created, true, err
}

func (s *Store) FindParticipantByPhone(ctx context.Context, phone string) (*domain.Participant, error) {
	return scanParticipant(s.db.QueryRowContext(ctx, `
		SELECT id, registration_code, first_name, last_name, phone,
		       class_code, class_label, level, photo_path,
		       poster_generated, poster_count, wants_ticket, created_at, updated_at
		FROM participants WHERE phone = $1
	`, phone))
}

func (s *Store) FindParticipantByID(ctx context.Context, id string) (*domain.Participant, error) {
	return scanParticipant(s.db.QueryRowContext(ctx, `
		SELECT id, registration_code, first_name, last_name, phone,
		       class_code, class_label, level, photo_path,
		       poster_generated, poster_count, wants_ticket, created_at, updated_at
		FROM participants WHERE id = $1
	`, id))
}

func scanParticipant(row rowScanner) (*domain.Participant, error) {
	var p domain.Participant
	err := row.Scan(
		&p.ID, &p.RegistrationCode, &p.FirstName, &p.LastName, &p.Phone,
		&p.ClassCode, &p.ClassLabel, &p.Level, &p.PhotoPath,
		&p.PosterGenerated, &p.PosterCount, &p.WantsTicket, &p.CreatedAt, &p.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if p.PhotoPath != "" {
		p.PhotoURL = "/api/v1/media/avatars/" + p.PhotoPath
	}
	return &p, nil
}
