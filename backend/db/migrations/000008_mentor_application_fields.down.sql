ALTER TABLE mentor_applications
    DROP COLUMN IF EXISTS kyc_document_id,
    DROP COLUMN IF EXISTS mentoring_style,
    DROP COLUMN IF EXISTS mentoring_areas,
    DROP COLUMN IF EXISTS payout_account,
    DROP COLUMN IF EXISTS weekly_commitment,
    DROP COLUMN IF EXISTS min_notice,
    DROP COLUMN IF EXISTS hourly_rate_cents,
    DROP COLUMN IF EXISTS reference_contact,
    DROP COLUMN IF EXISTS company,
    DROP COLUMN IF EXISTS applicant_role;
