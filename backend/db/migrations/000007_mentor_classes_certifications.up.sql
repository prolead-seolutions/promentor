ALTER TABLE cohort_programs
    ADD COLUMN IF NOT EXISTS mentor_id UUID,
    ADD COLUMN IF NOT EXISTS mentor_name VARCHAR(255) DEFAULT '',
    ADD COLUMN IF NOT EXISTS program_type VARCHAR(32) DEFAULT 'cohort',
    ADD COLUMN IF NOT EXISTS billing_interval VARCHAR(32) DEFAULT 'one_time',
    ADD COLUMN IF NOT EXISTS certificate_title VARCHAR(255) DEFAULT '',
    ADD COLUMN IF NOT EXISTS is_certified BOOLEAN DEFAULT false;

CREATE INDEX IF NOT EXISTS idx_cohort_programs_mentor_id ON cohort_programs(mentor_id);
CREATE INDEX IF NOT EXISTS idx_cohort_programs_type ON cohort_programs(program_type);
