ALTER TABLE profiles
    ADD COLUMN IF NOT EXISTS purple_badge_expires_at TIMESTAMPTZ NULL;
