package repository

import "context"

type LevelBreakdown struct {
	Level      string `json:"level"`
	Interested int    `json:"interested"`
	Confirmed  int    `json:"confirmed"`
}

type ClassBreakdown struct {
	ClassCode  string `json:"classCode"`
	ClassLabel string `json:"classLabel"`
	Level      string `json:"level"`
	Interested int    `json:"interested"`
	Confirmed  int    `json:"confirmed"`
}

type CollectorSummary struct {
	StaffID     string `json:"staffId"`
	StaffName   string `json:"staffName"`
	CashTickets int    `json:"cashTickets"`
	CashAmount  int    `json:"cashAmount"`
	WaveValid   int    `json:"waveValidated"`
}

type DashboardStats struct {
	TotalParticipants  int                `json:"totalParticipants"`
	PosterGenerated    int                `json:"posterGenerated"`
	TotalPosterRenders int                `json:"totalPosterRenders"`
	WantsTicketCount   int                `json:"wantsTicketCount"`
	PendingWaveCount   int                `json:"pendingWaveCount"`
	ConfirmedTickets   int                `json:"confirmedTickets"`
	WaveTickets        int                `json:"waveTickets"`
	CashTickets        int                `json:"cashTickets"`
	CheckedInTickets   int                `json:"checkedInTickets"`
	TotalRevenueFCFA   int                `json:"totalRevenueFcfa"`
	WaveRevenueFCFA    int                `json:"waveRevenueFcfa"`
	CashRevenueFCFA    int                `json:"cashRevenueFcfa"`
	TargetParticipants int                `json:"targetParticipants"`
	ByLevel            []LevelBreakdown   `json:"byLevel"`
	ByClass            []ClassBreakdown   `json:"byClass"`
	ByCollector        []CollectorSummary `json:"byCollector"`
}

func (s *Store) GetPublicCounts(ctx context.Context) (interested int, confirmed int, err error) {
	if err = s.db.QueryRowContext(ctx, `SELECT COUNT(1) FROM participants`).Scan(&interested); err != nil {
		return 0, 0, err
	}
	if err = s.db.QueryRowContext(ctx, `SELECT COUNT(1) FROM tickets WHERE status IN ('VALID','USED')`).Scan(&confirmed); err != nil {
		return 0, 0, err
	}
	return interested, confirmed, nil
}

func (s *Store) GetDashboardStats(ctx context.Context) (*DashboardStats, error) {
	st := &DashboardStats{
		ByLevel:     make([]LevelBreakdown, 0),
		ByClass:     make([]ClassBreakdown, 0),
		ByCollector: make([]CollectorSummary, 0),
	}

	_ = s.db.QueryRowContext(ctx, `SELECT target_participants FROM event_settings WHERE id = 1`).Scan(&st.TargetParticipants)

	if err := s.db.QueryRowContext(ctx, `
		SELECT
			COUNT(1),
			COALESCE(SUM(CASE WHEN poster_generated THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(poster_count), 0),
			COALESCE(SUM(CASE WHEN wants_ticket THEN 1 ELSE 0 END), 0)
		FROM participants
	`).Scan(&st.TotalParticipants, &st.PosterGenerated, &st.TotalPosterRenders, &st.WantsTicketCount); err != nil {
		return nil, err
	}

	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(1) FROM payments WHERE method = 'WAVE' AND status = 'PENDING'`).
		Scan(&st.PendingWaveCount); err != nil {
		return nil, err
	}

	if err := s.db.QueryRowContext(ctx, `
		SELECT
			COUNT(1),
			COALESCE(SUM(CASE WHEN pay.method = 'WAVE' THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN pay.method = 'CASH' THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN t.status = 'USED' THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(pay.amount), 0),
			COALESCE(SUM(CASE WHEN pay.method = 'WAVE' THEN pay.amount ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN pay.method = 'CASH' THEN pay.amount ELSE 0 END), 0)
		FROM tickets t
		JOIN payments pay ON pay.id = t.payment_id
		WHERE t.status IN ('VALID', 'USED')
	`).Scan(
		&st.ConfirmedTickets, &st.WaveTickets, &st.CashTickets, &st.CheckedInTickets,
		&st.TotalRevenueFCFA, &st.WaveRevenueFCFA, &st.CashRevenueFCFA,
	); err != nil {
		return nil, err
	}

	var err error
	if st.ByLevel, err = s.queryLevelBreakdown(ctx); err != nil {
		return nil, err
	}
	if st.ByClass, err = s.queryClassBreakdown(ctx); err != nil {
		return nil, err
	}
	if st.ByCollector, err = s.queryCollectorBreakdown(ctx); err != nil {
		return nil, err
	}
	return st, nil
}

func (s *Store) queryLevelBreakdown(ctx context.Context) ([]LevelBreakdown, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT p.level, COUNT(DISTINCT p.id),
		       COUNT(DISTINCT CASE WHEN t.status IN ('VALID','USED') THEN t.id END)
		FROM participants p
		LEFT JOIN tickets t ON t.participant_id = p.id
		GROUP BY p.level ORDER BY p.level ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]LevelBreakdown, 0)
	for rows.Next() {
		var r LevelBreakdown
		if err := rows.Scan(&r.Level, &r.Interested, &r.Confirmed); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *Store) queryClassBreakdown(ctx context.Context) ([]ClassBreakdown, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT p.class_code, p.class_label, p.level, COUNT(DISTINCT p.id) AS interested,
		       COUNT(DISTINCT CASE WHEN t.status IN ('VALID','USED') THEN t.id END)
		FROM participants p
		LEFT JOIN tickets t ON t.participant_id = p.id
		GROUP BY p.class_code, p.class_label, p.level
		ORDER BY interested DESC, p.class_label ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]ClassBreakdown, 0)
	for rows.Next() {
		var r ClassBreakdown
		if err := rows.Scan(&r.ClassCode, &r.ClassLabel, &r.Level, &r.Interested, &r.Confirmed); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *Store) queryCollectorBreakdown(ctx context.Context) ([]CollectorSummary, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT u.id, u.full_name,
		       COALESCE(SUM(CASE WHEN p.method = 'CASH' AND p.status = 'APPROVED' AND p.recorded_by_id = u.id THEN 1 ELSE 0 END), 0),
		       COALESCE(SUM(CASE WHEN p.method = 'CASH' AND p.status = 'APPROVED' AND p.recorded_by_id = u.id THEN p.amount ELSE 0 END), 0) AS cash_amt,
		       COALESCE(SUM(CASE WHEN p.method = 'WAVE' AND p.status = 'APPROVED' AND p.reviewed_by_id = u.id THEN 1 ELSE 0 END), 0) AS wave_val
		FROM staff_users u
		LEFT JOIN payments p ON (p.recorded_by_id = u.id OR p.reviewed_by_id = u.id)
		WHERE u.role IN ('SUPER_ADMIN', 'TREASURER')
		GROUP BY u.id, u.full_name
		ORDER BY cash_amt DESC, wave_val DESC, u.full_name ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]CollectorSummary, 0)
	for rows.Next() {
		var r CollectorSummary
		if err := rows.Scan(&r.StaffID, &r.StaffName, &r.CashTickets, &r.CashAmount, &r.WaveValid); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}
