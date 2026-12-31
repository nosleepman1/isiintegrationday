CREATE TABLE IF NOT EXISTS event_settings (
	id INTEGER PRIMARY KEY CHECK (id = 1),
	event_name TEXT NOT NULL,
	subtitle TEXT NOT NULL,
	event_date TEXT NOT NULL,
	event_location TEXT NOT NULL,
	ticket_price INTEGER NOT NULL,
	target_participants INTEGER NOT NULL,
	ticketing_enabled BOOLEAN NOT NULL DEFAULT TRUE,
	wave_payment_link TEXT NOT NULL,
	wave_merchant_name TEXT NOT NULL,
	wave_phone TEXT NOT NULL,
	classes_json JSONB NOT NULL,
	updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS staff_users (
	id TEXT PRIMARY KEY,
	full_name TEXT NOT NULL,
	email TEXT NOT NULL UNIQUE,
	phone TEXT NOT NULL DEFAULT '',
	role TEXT NOT NULL,
	active BOOLEAN NOT NULL DEFAULT TRUE,
	password_hash TEXT NOT NULL,
	created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS staff_sessions (
	token_hash TEXT PRIMARY KEY,
	staff_id TEXT NOT NULL REFERENCES staff_users(id) ON DELETE CASCADE,
	expires_at TIMESTAMPTZ NOT NULL,
	created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS participants (
	id TEXT PRIMARY KEY,
	registration_code TEXT NOT NULL UNIQUE,
	first_name TEXT NOT NULL,
	last_name TEXT NOT NULL,
	phone TEXT NOT NULL UNIQUE,
	class_code TEXT NOT NULL,
	class_label TEXT NOT NULL,
	level TEXT NOT NULL,
	photo_path TEXT NOT NULL DEFAULT '',
	poster_generated BOOLEAN NOT NULL DEFAULT FALSE,
	poster_count INTEGER NOT NULL DEFAULT 0,
	wants_ticket BOOLEAN NOT NULL DEFAULT TRUE,
	created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
	updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS payments (
	id TEXT PRIMARY KEY,
	participant_id TEXT NOT NULL REFERENCES participants(id) ON DELETE CASCADE,
	method TEXT NOT NULL,
	amount INTEGER NOT NULL,
	status TEXT NOT NULL,
	wave_transaction_id TEXT UNIQUE,
	wave_payer_phone TEXT NOT NULL DEFAULT '',
	proof_path TEXT NOT NULL DEFAULT '',
	note TEXT NOT NULL DEFAULT '',
	rejection_reason TEXT NOT NULL DEFAULT '',
	recorded_by_id TEXT REFERENCES staff_users(id),
	reviewed_by_id TEXT REFERENCES staff_users(id),
	reviewed_at TIMESTAMPTZ,
	created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS tickets (
	id TEXT PRIMARY KEY,
	ticket_code TEXT NOT NULL UNIQUE,
	qr_payload TEXT NOT NULL UNIQUE,
	participant_id TEXT NOT NULL UNIQUE REFERENCES participants(id) ON DELETE CASCADE,
	payment_id TEXT NOT NULL UNIQUE REFERENCES payments(id) ON DELETE CASCADE,
	status TEXT NOT NULL DEFAULT 'VALID',
	issued_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
	checked_in_at TIMESTAMPTZ,
	checked_in_by_id TEXT REFERENCES staff_users(id)
);

CREATE TABLE IF NOT EXISTS notifications (
	id TEXT PRIMARY KEY,
	type TEXT NOT NULL,
	title TEXT NOT NULL,
	message TEXT NOT NULL,
	actor_id TEXT NOT NULL DEFAULT '',
	actor_name TEXT NOT NULL DEFAULT '',
	meta_json JSONB NOT NULL DEFAULT '{}'::jsonb,
	created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_participants_phone ON participants(phone);
CREATE INDEX IF NOT EXISTS idx_participants_level ON participants(level);
CREATE INDEX IF NOT EXISTS idx_payments_status ON payments(status);
CREATE INDEX IF NOT EXISTS idx_payments_participant ON payments(participant_id);
CREATE INDEX IF NOT EXISTS idx_tickets_status ON tickets(status);
CREATE INDEX IF NOT EXISTS idx_notifications_created ON notifications(created_at DESC);

CREATE TABLE IF NOT EXISTS student_otps (
	id TEXT PRIMARY KEY,
	phone TEXT NOT NULL,
	code_hash TEXT NOT NULL,
	attempts INTEGER NOT NULL DEFAULT 0,
	expires_at TIMESTAMPTZ NOT NULL,
	consumed_at TIMESTAMPTZ,
	created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS student_sessions (
	token_hash TEXT PRIMARY KEY,
	participant_id TEXT NOT NULL REFERENCES participants(id) ON DELETE CASCADE,
	phone TEXT NOT NULL,
	expires_at TIMESTAMPTZ NOT NULL,
	created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_student_otps_phone_created ON student_otps(phone, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_student_sessions_expires ON student_sessions(expires_at);

ALTER TABLE payments ADD COLUMN IF NOT EXISTS wave_payer_phone TEXT NOT NULL DEFAULT '';
ALTER TABLE event_settings ADD COLUMN IF NOT EXISTS l1_ticket_price INTEGER NOT NULL DEFAULT 6000;
