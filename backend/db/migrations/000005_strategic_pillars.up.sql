-- 000005_strategic_pillars.up.sql
-- ProMentor Strategy Pillars: Calendar Sync, Session Attendance, Cohorts, Notification Preferences, Credentials, Connectors

CREATE TABLE IF NOT EXISTS calendar_sync_settings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL UNIQUE,
    provider VARCHAR(32) NOT NULL DEFAULT 'google',
    calendar_id VARCHAR(255) DEFAULT '',
    sync_enabled BOOLEAN DEFAULT true,
    import_busy_blocks BOOLEAN DEFAULT true,
    auto_create_events BOOLEAN DEFAULT true,
    last_synced_at TIMESTAMPTZ,
    sync_status VARCHAR(32) DEFAULT 'active',
    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS session_attendances (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    session_id UUID NOT NULL UNIQUE,
    mentor_joined_at TIMESTAMPTZ,
    mentee_joined_at TIMESTAMPTZ,
    grace_period_minutes INT DEFAULT 15,
    resolution_status VARCHAR(32) DEFAULT 'pending',
    action_applied VARCHAR(64) DEFAULT '',
    resolved_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS cohort_programs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    title VARCHAR(255) NOT NULL,
    slug VARCHAR(128) UNIQUE,
    description TEXT,
    role_track VARCHAR(64),
    duration_weeks INT DEFAULT 8,
    price_cents BIGINT DEFAULT 0,
    max_participants INT DEFAULT 25,
    start_date TIMESTAMPTZ NOT NULL,
    end_date TIMESTAMPTZ NOT NULL,
    status VARCHAR(32) DEFAULT 'published',
    curriculum_json TEXT,
    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS cohort_enrollments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    cohort_id UUID NOT NULL,
    user_id UUID NOT NULL,
    status VARCHAR(32) DEFAULT 'enrolled',
    progress_percent INT DEFAULT 0,
    completed_modules INT DEFAULT 0,
    total_modules INT DEFAULT 0,
    enrolled_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    completed_at TIMESTAMPTZ
);
CREATE INDEX IF NOT EXISTS idx_cohort_enrollments_user ON cohort_enrollments(user_id);
CREATE INDEX IF NOT EXISTS idx_cohort_enrollments_cohort ON cohort_enrollments(cohort_id);

CREATE TABLE IF NOT EXISTS notification_preferences (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL UNIQUE,
    email_session_alert BOOLEAN DEFAULT true,
    email_marketing BOOLEAN DEFAULT false,
    push_session_alert BOOLEAN DEFAULT true,
    push_messages BOOLEAN DEFAULT true,
    sms_session_alert BOOLEAN DEFAULT false,
    slack_webhook_url VARCHAR(512) DEFAULT '',
    quiet_hours_enabled BOOLEAN DEFAULT false,
    quiet_hours_start_utc VARCHAR(8) DEFAULT '22:00',
    quiet_hours_end_utc VARCHAR(8) DEFAULT '08:00',
    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS verified_credentials (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL,
    title VARCHAR(255) NOT NULL,
    category VARCHAR(64) NOT NULL,
    issuer_name VARCHAR(128) DEFAULT 'ProMentor Platform',
    verification_hash VARCHAR(128) NOT NULL UNIQUE,
    score_percent INT DEFAULT 100,
    skill_tags VARCHAR(255),
    metadata_json TEXT,
    issued_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    expires_at TIMESTAMPTZ
);
CREATE INDEX IF NOT EXISTS idx_verified_credentials_user ON verified_credentials(user_id);

CREATE TABLE IF NOT EXISTS ecosystem_connectors (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL,
    target VARCHAR(32) NOT NULL,
    webhook_url VARCHAR(512),
    api_token_encrypted TEXT,
    database_or_channel VARCHAR(128),
    sync_on_complete BOOLEAN DEFAULT true,
    sync_on_action_item BOOLEAN DEFAULT true,
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX IF NOT EXISTS idx_ecosystem_connectors_user ON ecosystem_connectors(user_id);

-- High-performance composite indexes for high-frequency queries
CREATE INDEX IF NOT EXISTS idx_calendar_sync_user_status ON calendar_sync_settings(user_id, sync_enabled);
CREATE INDEX IF NOT EXISTS idx_session_attendance_lookup ON session_attendances(session_id, resolution_status);
CREATE INDEX IF NOT EXISTS idx_cohort_enrollments_user_status ON cohort_enrollments(user_id, status);
CREATE INDEX IF NOT EXISTS idx_verified_credentials_hash ON verified_credentials(verification_hash);

