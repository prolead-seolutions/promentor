-- 000001_initial_schema.up.sql
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

CREATE TABLE IF NOT EXISTS users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email VARCHAR(255) UNIQUE NOT NULL,
    password_hash VARCHAR(255),
    role VARCHAR(32) NOT NULL DEFAULT 'mentee',
    is_active BOOLEAN NOT NULL DEFAULT true,
    oauth_provider VARCHAR(32),
    oauth_id VARCHAR(128),
    mfa_secret VARCHAR(128),
    is_mfa_enabled BOOLEAN DEFAULT false,
    email_verified_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_users_oauth_id ON users(oauth_id);
CREATE INDEX IF NOT EXISTS idx_users_deleted_at ON users(deleted_at);

CREATE TABLE IF NOT EXISTS profiles (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID UNIQUE NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    first_name VARCHAR(100),
    last_name VARCHAR(100),
    bio TEXT,
    avatar_url VARCHAR(512),
    industry VARCHAR(100),
    experience_level VARCHAR(50),
    skills TEXT,
    hourly_rate_cents BIGINT DEFAULT 0,
    timezone VARCHAR(64) DEFAULT 'UTC',
    languages VARCHAR(255) DEFAULT 'English',
    linkedin_url VARCHAR(255),
    github_url VARCHAR(255),
    average_rating DOUBLE PRECISION DEFAULT 0.0,
    review_count INT DEFAULT 0,
    notification_email BOOLEAN DEFAULT true,
    notification_in_app BOOLEAN DEFAULT true,
    notification_reminders BOOLEAN DEFAULT true,
    notification_messages BOOLEAN DEFAULT true,
    notification_announcements BOOLEAN DEFAULT true,
    is_mentor_approved BOOLEAN DEFAULT false,
    is_accepting_mentees BOOLEAN DEFAULT true,
    profile_completeness INT DEFAULT 0,
    skill_vector TEXT,
    goal_vector TEXT,
    category_rating_communication DOUBLE PRECISION DEFAULT 0.0,
    category_rating_expertise DOUBLE PRECISION DEFAULT 0.0,
    category_rating_preparedness DOUBLE PRECISION DEFAULT 0.0,
    category_rating_value DOUBLE PRECISION DEFAULT 0.0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS sessions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    mentee_id UUID NOT NULL REFERENCES users(id),
    mentor_id UUID NOT NULL REFERENCES users(id),
    session_date DATE NOT NULL,
    start_time TIME NOT NULL,
    end_time TIME NOT NULL,
    timezone VARCHAR(64) DEFAULT 'UTC',
    status VARCHAR(32) NOT NULL DEFAULT 'scheduled',
    meeting_link VARCHAR(255),
    recording_url VARCHAR(512),
    cancellation_reason TEXT,
    cancelled_at TIMESTAMPTZ,
    refund_amount_cents BIGINT DEFAULT 0,
    rescheduled_from_id UUID,
    reschedule_reason TEXT,
    capacity INT DEFAULT 1,
    buffer_minutes INT DEFAULT 0,
    is_recurring BOOLEAN DEFAULT false,
    recurring_group_id UUID,
    goal_status VARCHAR(64) DEFAULT 'pending',
    is_reminded BOOLEAN DEFAULT false,
    reminder_sent_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_sessions_mentee ON sessions(mentee_id);
CREATE INDEX IF NOT EXISTS idx_sessions_mentor ON sessions(mentor_id);
CREATE INDEX IF NOT EXISTS idx_sessions_status ON sessions(status);
CREATE INDEX IF NOT EXISTS idx_sessions_date ON sessions(session_date);
