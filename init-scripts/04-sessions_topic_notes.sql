-- 000004_sessions_topic_notes.up.sql
ALTER TABLE sessions ADD COLUMN IF NOT EXISTS topic VARCHAR(255) DEFAULT '';
ALTER TABLE sessions ADD COLUMN IF NOT EXISTS notes TEXT DEFAULT '';
UPDATE sessions SET topic = '1:1 Mentorship Strategy Session' WHERE topic IS NULL OR topic = '';
UPDATE sessions SET notes = 'Focus on career progression, architectural review, and leadership roadmap.' WHERE notes IS NULL OR notes = '';
