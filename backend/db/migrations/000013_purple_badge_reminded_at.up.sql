ALTER TABLE profiles
    ADD COLUMN IF NOT EXISTS purple_badge_reminded_at TIMESTAMPTZ NULL;
