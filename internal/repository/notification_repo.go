package repository

import (
	"context"
	"fmt"
	"time"

	"isiintegrationday/internal/domain"
)

func (s *Store) CreateNotification(ctx context.Context, n domain.Notification) (*domain.Notification, error) {
	n.ID = domain.NewID()
	n.CreatedAt = time.Now().UTC()
	if n.MetaJSON == "" {
		n.MetaJSON = "{}"
	}
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO notifications (id, type, title, message, actor_id, actor_name, meta_json, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7::jsonb, $8)
	`, n.ID, n.Type, n.Title, n.Message, n.ActorID, n.ActorName, n.MetaJSON, n.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("create notification: %w", err)
	}
	return &n, nil
}

func (s *Store) ListNotifications(ctx context.Context, limit int) ([]domain.Notification, error) {
	if limit <= 0 || limit > 100 {
		limit = 40
	}
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, type, title, message, actor_id, actor_name, meta_json::text, created_at
		FROM notifications ORDER BY created_at DESC LIMIT $1
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]domain.Notification, 0)
	for rows.Next() {
		var n domain.Notification
		if err := rows.Scan(&n.ID, &n.Type, &n.Title, &n.Message, &n.ActorID, &n.ActorName, &n.MetaJSON, &n.CreatedAt); err != nil {
			return nil, err
		}
		list = append(list, n)
	}
	return list, rows.Err()
}
