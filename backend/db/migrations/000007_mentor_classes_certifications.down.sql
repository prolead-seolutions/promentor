DROP INDEX IF EXISTS idx_cohort_programs_type;
DROP INDEX IF EXISTS idx_cohort_programs_mentor_id;

ALTER TABLE cohort_programs
    DROP COLUMN IF EXISTS is_certified,
    DROP COLUMN IF EXISTS certificate_title,
    DROP COLUMN IF EXISTS billing_interval,
    DROP COLUMN IF EXISTS program_type,
    DROP COLUMN IF EXISTS mentor_name,
    DROP COLUMN IF EXISTS mentor_id;
