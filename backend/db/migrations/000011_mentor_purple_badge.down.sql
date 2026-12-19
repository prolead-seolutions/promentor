ALTER TABLE profiles
    DROP COLUMN IF EXISTS purple_badge_fee_paid_cents,
    DROP COLUMN IF EXISTS purple_badge_paid_at,
    DROP COLUMN IF EXISTS purple_badge_reviewed_at,
    DROP COLUMN IF EXISTS purple_badge_reviewed_by,
    DROP COLUMN IF EXISTS purple_badge_notes,
    DROP COLUMN IF EXISTS purple_badge_cert_url,
    DROP COLUMN IF EXISTS purple_badge_status;

DELETE FROM system_settings WHERE key = 'purple_badge_fee_cents';
