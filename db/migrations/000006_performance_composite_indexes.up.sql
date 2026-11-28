-- 000006_performance_composite_indexes.up.sql
-- ProMentor High-Concurrency Composite Performance Indexes

-- Speed up mentor availability overlap seeks and session range queries
CREATE INDEX IF NOT EXISTS idx_sessions_mentor_date_time ON sessions(mentor_id, session_date, start_time);

-- Speed up user session history lookups filtered by status
CREATE INDEX IF NOT EXISTS idx_sessions_mentee_status ON sessions(mentee_id, status);
CREATE INDEX IF NOT EXISTS idx_sessions_mentor_status ON sessions(mentor_id, status);

-- Speed up time-series audit log pruning and analytics
CREATE INDEX IF NOT EXISTS idx_audit_logs_created_at ON audit_logs(created_at);

-- Speed up unread notification badge lookups
CREATE INDEX IF NOT EXISTS idx_notifications_user_read ON notifications(user_id, is_read, created_at);

-- Speed up mentor review filtering and rating aggregation
CREATE INDEX IF NOT EXISTS idx_reviews_reviewee_rating ON reviews(reviewee_id, rating);

-- Speed up direct message conversation chronological seeks
CREATE INDEX IF NOT EXISTS idx_messages_conversation ON messages(sender_id, receiver_id, created_at);
