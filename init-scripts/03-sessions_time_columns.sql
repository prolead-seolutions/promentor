-- 000003_sessions_time_columns.up.sql
DO $$ BEGIN
    BEGIN
        ALTER TABLE sessions ALTER COLUMN start_time TYPE time without time zone USING start_time::time;
    EXCEPTION WHEN OTHERS THEN NULL;
    END;
    BEGIN
        ALTER TABLE sessions ALTER COLUMN end_time TYPE time without time zone USING end_time::time;
    EXCEPTION WHEN OTHERS THEN NULL;
    END;
END $$;
