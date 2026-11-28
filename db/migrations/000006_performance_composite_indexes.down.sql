-- 000006_performance_composite_indexes.down.sql
DROP INDEX IF EXISTS idx_sessions_mentor_date_time;
DROP INDEX IF EXISTS idx_sessions_mentee_status;
DROP INDEX IF EXISTS idx_sessions_mentor_status;
DROP INDEX IF EXISTS idx_audit_logs_created_at;
DROP INDEX IF EXISTS idx_notifications_user_read;
DROP INDEX IF EXISTS idx_reviews_mentor_rating;
DROP INDEX IF EXISTS idx_messages_session_created;
