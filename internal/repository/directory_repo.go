package repository

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"
)

type ParticipantOverview struct {
	ID               string     `json:"id"`
	RegistrationCode string     `json:"registrationCode"`
	FirstName        string     `json:"firstName"`
	LastName         string     `json:"lastName"`
	Phone            string     `json:"phone"`
	ClassCode        string     `json:"classCode"`
	ClassLabel       string     `json:"classLabel"`
	Level            string     `json:"level"`
	PhotoURL         string     `json:"photoUrl,omitempty"`
	PosterGenerated  bool       `json:"posterGenerated"`
	PosterCount      int        `json:"posterCount"`
	WantsTicket      bool       `json:"wantsTicket"`
	PaymentStatus    string     `json:"paymentStatus"`
	PaymentMethod    string     `json:"paymentMethod,omitempty"`
	AmountPaid       int        `json:"amountPaid"`
	TicketCode       string     `json:"ticketCode,omitempty"`
	TicketStatus     string     `json:"ticketStatus,omitempty"`
	CheckedInAt      *time.Time `json:"checkedInAt,omitempty"`
	CreatedAt        time.Time  `json:"createdAt"`
}

func (s *Store) ListParticipantOverviews(ctx context.Context, search, level, status string) ([]ParticipantOverview, error) {
	var sb strings.Builder
	sb.WriteString(`
		SELECT p.id, p.registration_code, p.first_name, p.last_name, p.phone,
		       p.class_code, p.class_label, p.level, p.photo_path,
		       p.poster_generated, p.poster_count, p.wants_ticket,
		       COALESCE(t.ticket_code, ''), COALESCE(t.status, ''), t.checked_in_at,
		       COALESCE(lp.status, 'NONE'), COALESCE(lp.method, ''), COALESCE(lp.amount, 0),
		       p.created_at
		FROM participants p
		LEFT JOIN tickets t ON t.participant_id = p.id
		LEFT JOIN LATERAL (
			SELECT status, method, amount
			FROM payments
			WHERE participant_id = p.id
			ORDER BY created_at DESC LIMIT 1
		) lp ON TRUE
		WHERE 1=1
	`)

	args := make([]any, 0, 3)
	argIdx := 1
	if trimmed := strings.TrimSpace(search); trimmed != "" {
		like := "%" + trimmed + "%"
		sb.WriteString(fmt.Sprintf(
			` AND (p.first_name ILIKE $%d OR p.last_name ILIKE $%d OR p.phone ILIKE $%d OR p.registration_code ILIKE $%d OR COALESCE(t.ticket_code,'') ILIKE $%d)`,
			argIdx, argIdx, argIdx, argIdx, argIdx,
		))
		args = append(args, like)
		argIdx++
	}
	if trimmed := strings.TrimSpace(level); trimmed != "" {
		sb.WriteString(fmt.Sprintf(` AND p.level = $%d`, argIdx))
		args = append(args, trimmed)
	}

	switch status {
	case "CONFIRMED":
		sb.WriteString(` AND t.status IN ('VALID', 'USED')`)
	case "CHECKED_IN":
		sb.WriteString(` AND t.status = 'USED'`)
	case "PENDING_WAVE":
		sb.WriteString(` AND lp.status = 'PENDING'`)
	case "INTERESTED_ONLY":
		sb.WriteString(` AND t.id IS NULL AND COALESCE(lp.status, 'NONE') != 'PENDING'`)
	}
	sb.WriteString(` ORDER BY p.created_at DESC LIMIT 500`)

	rows, err := s.db.QueryContext(ctx, sb.String(), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]ParticipantOverview, 0)
	for rows.Next() {
		var (
			o           ParticipantOverview
			photoPath   string
			checkedInAt sql.NullTime
		)
		if err := rows.Scan(
			&o.ID, &o.RegistrationCode, &o.FirstName, &o.LastName, &o.Phone,
			&o.ClassCode, &o.ClassLabel, &o.Level, &photoPath,
			&o.PosterGenerated, &o.PosterCount, &o.WantsTicket,
			&o.TicketCode, &o.TicketStatus, &checkedInAt,
			&o.PaymentStatus, &o.PaymentMethod, &o.AmountPaid,
			&o.CreatedAt,
		); err != nil {
			return nil, err
		}
		if photoPath != "" {
			o.PhotoURL = "/api/v1/media/avatars/" + photoPath
		}
		o.CheckedInAt = nullTimePtr(checkedInAt)
		list = append(list, o)
	}
	return list, rows.Err()
}
