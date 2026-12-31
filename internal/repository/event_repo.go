package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"isiintegrationday/internal/domain"
)

func (s *Store) GetEventSettings(ctx context.Context) (*domain.EventSettings, error) {
	var (
		st          domain.EventSettings
		classesJSON []byte
	)
	err := s.db.QueryRowContext(ctx, `
		SELECT event_name, subtitle, event_date, event_location,
		       l1_ticket_price, ticket_price, target_participants, ticketing_enabled,
		       wave_payment_link, wave_merchant_name, wave_phone,
		       classes_json, updated_at
		FROM event_settings WHERE id = 1
	`).Scan(
		&st.EventName, &st.Subtitle, &st.EventDate, &st.EventLocation,
		&st.L1TicketPrice, &st.TicketPrice, &st.TargetParticipants, &st.TicketingEnabled,
		&st.WavePaymentLink, &st.WaveMerchantName, &st.WavePhone,
		&classesJSON, &st.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("get event settings: %w", err)
	}
	if err := json.Unmarshal(classesJSON, &st.Classes); err != nil {
		st.Classes = []domain.ClassOption{}
	}
	return &st, nil
}

func (s *Store) UpdateEventSettings(ctx context.Context, st domain.EventSettings) (*domain.EventSettings, error) {
	classesBytes, err := json.Marshal(st.Classes)
	if err != nil {
		return nil, fmt.Errorf("marshal classes: %w", err)
	}
	_, err = s.db.ExecContext(ctx, `
		UPDATE event_settings
		SET event_name = $1, subtitle = $2, event_date = $3, event_location = $4,
		    l1_ticket_price = $5, ticket_price = $6, target_participants = $7, ticketing_enabled = $8,
		    wave_payment_link = $9, wave_merchant_name = $10, wave_phone = $11,
		    classes_json = $12::jsonb, updated_at = $13
		WHERE id = 1
	`,
		st.EventName, st.Subtitle, st.EventDate, st.EventLocation,
		st.L1TicketPrice, st.TicketPrice, st.TargetParticipants, st.TicketingEnabled,
		st.WavePaymentLink, st.WaveMerchantName, st.WavePhone,
		string(classesBytes), time.Now().UTC(),
	)
	if err != nil {
		return nil, fmt.Errorf("update event settings: %w", err)
	}
	return s.GetEventSettings(ctx)
}
