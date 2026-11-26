BEGIN;

-- 1. Remove all seeded reports & disputes
DELETE FROM reports WHERE entity_id IN (
  SELECT id FROM sessions WHERE mentee_id NOT IN ('ac1da602-2aa0-4f33-9aa0-5ced00abf397')
) OR reporter_id NOT IN ('ac1da602-2aa0-4f33-9aa0-5ced00abf397', '0f740f32-d935-4c9e-a749-c70d7de874c1', '1146a5f3-a33c-44e4-b50e-373f1d331b78');

DELETE FROM disputes WHERE opened_by NOT IN ('ac1da602-2aa0-4f33-9aa0-5ced00abf397', '0f740f32-d935-4c9e-a749-c70d7de874c1', '1146a5f3-a33c-44e4-b50e-373f1d331b78');

-- 2. Remove all seeded marketing & coupons & organisations
DELETE FROM marketing_campaigns;
DELETE FROM coupons;
DELETE FROM organisations;

-- 3. Remove all seeded audit logs
DELETE FROM audit_logs;

-- 4. Remove all seeded escrow holds
DELETE FROM escrow_holds;

-- 5. Remove all seeded session items, notes, agendas, reviews, and sessions
DELETE FROM reviews WHERE reviewer_id NOT IN ('ac1da602-2aa0-4f33-9aa0-5ced00abf397', '0f740f32-d935-4c9e-a749-c70d7de874c1', '1146a5f3-a33c-44e4-b50e-373f1d331b78');
DELETE FROM session_notes;
DELETE FROM session_agenda_items;
DELETE FROM session_agendas;
DELETE FROM sessions WHERE mentee_id NOT IN ('ac1da602-2aa0-4f33-9aa0-5ced00abf397') OR mentor_id NOT IN ('ac1da602-2aa0-4f33-9aa0-5ced00abf397', '0f740f32-d935-4c9e-a749-c70d7de874c1', '1146a5f3-a33c-44e4-b50e-373f1d331b78');

-- 6. Remove all seeded mentor applications
DELETE FROM mentor_applications WHERE user_id NOT IN ('ac1da602-2aa0-4f33-9aa0-5ced00abf397', '0f740f32-d935-4c9e-a749-c70d7de874c1', '1146a5f3-a33c-44e4-b50e-373f1d331b78');

-- 7. Remove all seeded users & profiles, preserving ONLY the authentic users
DELETE FROM profiles WHERE user_id NOT IN ('ac1da602-2aa0-4f33-9aa0-5ced00abf397', '0f740f32-d935-4c9e-a749-c70d7de874c1', '1146a5f3-a33c-44e4-b50e-373f1d331b78');
DELETE FROM users WHERE id NOT IN ('ac1da602-2aa0-4f33-9aa0-5ced00abf397', '0f740f32-d935-4c9e-a749-c70d7de874c1', '1146a5f3-a33c-44e4-b50e-373f1d331b78');

COMMIT;
