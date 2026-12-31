package database

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"golang.org/x/crypto/bcrypt"
	"isiintegrationday/internal/config"
	"isiintegrationday/internal/domain"
)

func DefaultClasses() []domain.ClassOption {
	return []domain.ClassOption{
		{Code: "L1-GL", Label: "L1 Génie Logiciel", Level: "L1"},
		{Code: "L1-RI", Label: "L1 Réseaux & Systèmes", Level: "L1"},
		{Code: "L1-IAGE", Label: "L1 Informatique Appliquée (IAGE)", Level: "L1"},
		{Code: "L1-CYBER", Label: "L1 Cybersécurité", Level: "L1"},
		{Code: "L1-MM", Label: "L1 Multimédia & Web", Level: "L1"},
		{Code: "L2-GL", Label: "L2 Génie Logiciel", Level: "L2"},
		{Code: "L2-RI", Label: "L2 Réseaux & Systèmes", Level: "L2"},
		{Code: "L2-IAGE", Label: "L2 Informatique Appliquée (IAGE)", Level: "L2"},
		{Code: "L2-CYBER", Label: "L2 Cybersécurité", Level: "L2"},
		{Code: "L3-GL", Label: "L3 Génie Logiciel", Level: "L3"},
		{Code: "L3-RI", Label: "L3 Réseaux & Systèmes", Level: "L3"},
		{Code: "L3-IAGE", Label: "L3 Informatique Appliquée (IAGE)", Level: "L3"},
		{Code: "L3-CYBER", Label: "L3 Cybersécurité", Level: "L3"},
		{Code: "M1-GL", Label: "Master 1 Génie Logiciel", Level: "Master"},
		{Code: "M2-GL", Label: "Master 2 Génie Logiciel", Level: "Master"},
	}
}

func seedDefaults(ctx context.Context, db *sql.DB, cfg config.Config) error {
	now := time.Now().UTC()

	var settingsCount int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(1) FROM event_settings WHERE id = 1`).Scan(&settingsCount); err != nil {
		return err
	}
	if settingsCount == 0 {
		classesBytes, err := json.Marshal(DefaultClasses())
		if err != nil {
			return err
		}
		_, err = db.ExecContext(ctx, `
			INSERT INTO event_settings (
				id, event_name, subtitle, event_date, event_location,
				l1_ticket_price, ticket_price, target_participants, ticketing_enabled,
				wave_payment_link, wave_merchant_name, wave_phone,
				classes_json, updated_at
			) VALUES (1, $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12::jsonb, $13)`,
			"Journée d'Intégration ISI 2026",
			"Institut Supérieur d'Informatique — Campus Keur Massar",
			"Samedi 28 Mars 2026 · 09h00",
			"Campus ISI Keur Massar / Espace Événementiel",
			6000,
			7000,
			200,
			true,
			"https://pay.wave.com/m/M_sn_isi_keur_massar_2026/c/sn/",
			"Comité Intégration ISI Keur Massar",
			"+221 77 000 00 00",
			string(classesBytes),
			now,
		)
		if err != nil {
			return fmt.Errorf("seed event_settings: %w", err)
		}
	}

	var staffCount int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(1) FROM staff_users`).Scan(&staffCount); err != nil {
		return err
	}
	if staffCount == 0 {
		hash, err := bcrypt.GenerateFromPassword([]byte(cfg.DefaultAdminPass), bcrypt.DefaultCost)
		if err != nil {
			return fmt.Errorf("hash default admin password: %w", err)
		}
		_, err = db.ExecContext(ctx, `
			INSERT INTO staff_users (id, full_name, email, phone, role, active, password_hash, created_at)
			VALUES ($1, $2, LOWER($3), $4, $5, TRUE, $6, $7)`,
			domain.NewID(),
			cfg.DefaultAdminName,
			cfg.DefaultAdminEmail,
			"+221770000000",
			string(domain.RoleSuperAdmin),
			string(hash),
			now,
		)
		if err != nil {
			return fmt.Errorf("seed default admin: %w", err)
		}
	}

	return nil
}
