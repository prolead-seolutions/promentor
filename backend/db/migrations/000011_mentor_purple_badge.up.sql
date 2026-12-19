ALTER TABLE profiles
    ADD COLUMN IF NOT EXISTS purple_badge_status VARCHAR(32) NOT NULL DEFAULT 'none',
    ADD COLUMN IF NOT EXISTS purple_badge_cert_url TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS purple_badge_notes TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS purple_badge_reviewed_by UUID NULL,
    ADD COLUMN IF NOT EXISTS purple_badge_reviewed_at TIMESTAMPTZ NULL,
    ADD COLUMN IF NOT EXISTS purple_badge_paid_at TIMESTAMPTZ NULL,
    ADD COLUMN IF NOT EXISTS purple_badge_fee_paid_cents BIGINT NOT NULL DEFAULT 0;

INSERT INTO system_settings (key, value, description)
VALUES ('purple_badge_fee_cents', '4900', 'Fee in cents required from approved mentors to activate/keep their purple verification badge')
ON CONFLICT (key) DO NOTHING;
