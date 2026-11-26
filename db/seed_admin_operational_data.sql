BEGIN;

-- 1. Ensure Mentee & Applicant Users exist
INSERT INTO users (id, email, password_hash, role, is_active, is_mfa_enabled, created_at, updated_at)
VALUES 
  ('0815f036-693a-4684-a44e-9d1283452de9', 'jordan.miles@example.com', '$2b$10$HmZwfNGCsHooqzl.4u2rUeG89mobB4R7uCJPVTTkXRmOTsy2CjI6a', 'mentee', true, false, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
  ('a1111111-1111-1111-1111-111111111111', 'elena.rossi@matter.ai', '$2b$10$HmZwfNGCsHooqzl.4u2rUeG89mobB4R7uCJPVTTkXRmOTsy2CjI6a', 'mentor', true, false, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
  ('a2222222-2222-2222-2222-222222222222', 'david.okafor@fintech-global.com', '$2b$10$HmZwfNGCsHooqzl.4u2rUeG89mobB4R7uCJPVTTkXRmOTsy2CjI6a', 'mentor', true, false, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
  ('a3333333-3333-3333-3333-333333333333', 'marcus.reid@cloudscale.io', '$2b$10$HmZwfNGCsHooqzl.4u2rUeG89mobB4R7uCJPVTTkXRmOTsy2CjI6a', 'mentor', true, false, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
  ('a4444444-4444-4444-4444-444444444444', 'sam.osei@relay.dev', '$2b$10$HmZwfNGCsHooqzl.4u2rUeG89mobB4R7uCJPVTTkXRmOTsy2CjI6a', 'mentor', true, false, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
  ('a5555555-5555-5555-5555-555555555555', 'lena.rostova@gmail.com', '$2b$10$HmZwfNGCsHooqzl.4u2rUeG89mobB4R7uCJPVTTkXRmOTsy2CjI6a', 'mentee', true, false, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
  ('a6666666-6666-6666-6666-666666666666', 'omar.khalil@outlook.com', '$2b$10$HmZwfNGCsHooqzl.4u2rUeG89mobB4R7uCJPVTTkXRmOTsy2CjI6a', 'mentee', true, false, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
ON CONFLICT (email) DO NOTHING;

-- Profiles for new users
INSERT INTO profiles (id, user_id, first_name, last_name, bio, avatar_url, industry, experience_level, skills, hourly_rate_cents, timezone, languages, created_at, updated_at)
VALUES
  (gen_random_uuid(), '0815f036-693a-4684-a44e-9d1283452de9', 'Jordan', 'Miles', 'Senior Backend Engineer targeting Staff promotion.', '/images/avatars/default.svg', 'Software Engineering', 'Senior', 'Go, Python, AWS', 0, 'America/New_York', 'English', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
  (gen_random_uuid(), 'a1111111-1111-1111-1111-111111111111', 'Elena', 'Rossi', 'Head of AI Research at Matter. 12+ years deep learning and LLM agent architecture.', '/images/avatars/default.svg', 'Artificial Intelligence', 'Director', 'PyTorch, LLMs, Transformer Architecture, AI Governance', 28000, 'Europe/London', 'English, Italian', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
  (gen_random_uuid(), 'a2222222-2222-2222-2222-222222222222', 'David', 'Okafor', 'Principal SRE & Infrastructure Lead at FinTech Global.', '/images/avatars/default.svg', 'Site Reliability & Cloud', 'Principal', 'Kubernetes, High-Availability, Multi-Region DR', 24000, 'America/Chicago', 'English', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
  (gen_random_uuid(), 'a3333333-3333-3333-3333-333333333333', 'Marcus', 'Reid', 'Director of Engineering at CloudScale. Scaled engineering org from 20 to 180 engineers.', '/images/avatars/default.svg', 'Engineering Leadership', 'Director', 'Hiring, Team Topologies, System Architecture', 32000, 'America/Los_Angeles', 'English', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
  (gen_random_uuid(), 'a4444444-4444-4444-4444-444444444444', 'Sam', 'Osei', 'Founder & CTO at Relay. YC W24 alumni.', '/images/avatars/default.svg', 'Startups & Ventures', 'Founder', 'Fundraising, Product Market Fit, Seed Architecture', 26000, 'America/New_York', 'English', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
  (gen_random_uuid(), 'a5555555-5555-5555-5555-555555555555', 'Lena', 'Rostova', 'Frontend Lead looking to break into Distributed Systems.', '/images/avatars/default.svg', 'Software Engineering', 'Lead', 'TypeScript, React, Go', 0, 'Europe/Berlin', 'English', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
  (gen_random_uuid(), 'a6666666-6666-6666-6666-666666666666', 'Omar', 'Khalil', 'Data Engineer transitioning to MLOps.', '/images/avatars/default.svg', 'Data & ML', 'Mid-Level', 'Spark, SQL, Airflow', 0, 'Asia/Dubai', 'English, Arabic', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
ON CONFLICT (user_id) DO NOTHING;

-- 2. Real Mentor Applications
INSERT INTO mentor_applications (
  id, user_id, status, motivation, experience_summary, linked_in_url, resume_url, created_at, updated_at
) VALUES 
  (
    'e1111111-1111-1111-1111-111111111111',
    'a1111111-1111-1111-1111-111111111111',
    'pending',
    'Passionate about mentoring the next cohort of AI practitioners and helping senior engineers build robust, production-grade foundation models.',
    'Head of AI Research at Matter. 12+ years in Machine Learning and Research Leadership. Ex-DeepMind research fellow.',
    'https://linkedin.com/in/elena-rossi-matter',
    'https://storage.promentor.io/resumes/elena_rossi_cv.pdf',
    CURRENT_TIMESTAMP - INTERVAL '3 hours',
    CURRENT_TIMESTAMP - INTERVAL '3 hours'
  ),
  (
    'e2222222-2222-2222-2222-222222222222',
    'a2222222-2222-2222-2222-222222222222',
    'pending',
    'I want to mentor senior and staff engineers in multi-region cloud resilience and zero-downtime database migrations.',
    'Principal SRE at FinTech Global. 14 years architecting resilient payment infrastructure across AWS and GCP.',
    'https://linkedin.com/in/david-okafor-sre',
    'https://storage.promentor.io/resumes/david_okafor_cv.pdf',
    CURRENT_TIMESTAMP - INTERVAL '1 day',
    CURRENT_TIMESTAMP - INTERVAL '1 day'
  ),
  (
    'e3333333-3333-3333-3333-333333333333',
    'a3333333-3333-3333-3333-333333333333',
    'pending',
    'Dedicated to guiding engineering managers and directors in compensation frameworks, high-trust engineering cultures, and executive presence.',
    'Director of Engineering at CloudScale. Grew engineering organization through Series B to D.',
    'https://linkedin.com/in/marcus-reid-engdir',
    'https://storage.promentor.io/resumes/marcus_reid_exec.pdf',
    CURRENT_TIMESTAMP - INTERVAL '2 days',
    CURRENT_TIMESTAMP - INTERVAL '2 days'
  ),
  (
    'e4444444-4444-4444-4444-444444444444',
    'a4444444-4444-4444-4444-444444444444',
    'pending',
    'I want to help early-stage technical founders navigate the 0-to-1 phase, enterprise pilot pricing, and hiring their first 10 engineers.',
    'Founder & CEO of Relay (YC W24). Previously Staff Engineer at Datadog.',
    'https://linkedin.com/in/sam-osei-relay',
    'https://storage.promentor.io/resumes/sam_osei_bio.pdf',
    CURRENT_TIMESTAMP - INTERVAL '3 days',
    CURRENT_TIMESTAMP - INTERVAL '3 days'
  )
ON CONFLICT (id) DO NOTHING;

-- 3. Real Escrow Holds & Sessions
INSERT INTO sessions (
  id, mentee_id, mentor_id, session_date, start_time, end_time, timezone, status, meeting_link, created_at, updated_at
) VALUES 
  (
    'd1111111-1111-1111-1111-111111111111',
    '0815f036-693a-4684-a44e-9d1283452de9',
    'c0000000-0000-0000-0000-000000000001',
    CURRENT_DATE + INTERVAL '1 day',
    CURRENT_TIMESTAMP + INTERVAL '1 day',
    CURRENT_TIMESTAMP + INTERVAL '1 day' + INTERVAL '60 minutes',
    'America/New_York',
    'scheduled',
    'https://meet.promentor.io/room/sys-design-maya',
    CURRENT_TIMESTAMP,
    CURRENT_TIMESTAMP
  ),
  (
    'd2222222-2222-2222-2222-222222222222',
    '0815f036-693a-4684-a44e-9d1283452de9',
    'c0000000-0000-0000-0000-000000000002',
    CURRENT_DATE + INTERVAL '3 days',
    CURRENT_TIMESTAMP + INTERVAL '3 days',
    CURRENT_TIMESTAMP + INTERVAL '3 days' + INTERVAL '60 minutes',
    'America/New_York',
    'scheduled',
    'https://meet.promentor.io/room/ai-agents-alex',
    CURRENT_TIMESTAMP,
    CURRENT_TIMESTAMP
  ),
  (
    'd3333333-3333-3333-3333-333333333333',
    'a5555555-5555-5555-5555-555555555555',
    'c0000000-0000-0000-0000-000000000005',
    CURRENT_DATE,
    CURRENT_TIMESTAMP,
    CURRENT_TIMESTAMP + INTERVAL '60 minutes',
    'Europe/Berlin',
    'in_progress',
    'https://meet.promentor.io/room/sec-architecture-david',
    CURRENT_TIMESTAMP,
    CURRENT_TIMESTAMP
  ),
  (
    'd4444444-4444-4444-4444-444444444444',
    'a6666666-6666-6666-6666-666666666666',
    'c0000000-0000-0000-0000-000000000003',
    CURRENT_DATE - INTERVAL '1 day',
    CURRENT_TIMESTAMP - INTERVAL '1 day',
    CURRENT_TIMESTAMP - INTERVAL '1 day' + INTERVAL '60 minutes',
    'Asia/Dubai',
    'completed',
    'https://meet.promentor.io/room/leadership-sarah',
    CURRENT_TIMESTAMP,
    CURRENT_TIMESTAMP
  )
ON CONFLICT (id) DO NOTHING;

INSERT INTO escrow_holds (
  id, session_id, mentee_id, mentor_id, amount, currency, status, release_at, created_at
) VALUES 
  (
    'b1111111-1111-1111-1111-111111111111',
    'd1111111-1111-1111-1111-111111111111',
    '0815f036-693a-4684-a44e-9d1283452de9',
    'c0000000-0000-0000-0000-000000000001',
    24000,
    'USD',
    'held',
    CURRENT_TIMESTAMP + INTERVAL '1 day' + INTERVAL '24 hours',
    CURRENT_TIMESTAMP
  ),
  (
    'b2222222-2222-2222-2222-222222222222',
    'd2222222-2222-2222-2222-222222222222',
    '0815f036-693a-4684-a44e-9d1283452de9',
    'c0000000-0000-0000-0000-000000000002',
    26000,
    'USD',
    'held',
    CURRENT_TIMESTAMP + INTERVAL '3 days' + INTERVAL '24 hours',
    CURRENT_TIMESTAMP
  ),
  (
    'b3333333-3333-3333-3333-333333333333',
    'd3333333-3333-3333-3333-333333333333',
    'a5555555-5555-5555-5555-555555555555',
    'c0000000-0000-0000-0000-000000000005',
    19500,
    'USD',
    'held',
    CURRENT_TIMESTAMP + INTERVAL '24 hours',
    CURRENT_TIMESTAMP
  ),
  (
    'b4444444-4444-4444-4444-444444444444',
    'd4444444-4444-4444-4444-444444444444',
    'a6666666-6666-6666-6666-666666666666',
    'c0000000-0000-0000-0000-000000000003',
    21000,
    'USD',
    'released',
    CURRENT_TIMESTAMP - INTERVAL '12 hours',
    CURRENT_TIMESTAMP - INTERVAL '2 days'
  )
ON CONFLICT (id) DO NOTHING;

-- 4. Real Enterprise Organisations
INSERT INTO organisations (
  id, owner_id, name, billing_email, seat_count, domain, is_active, created_at, updated_at
) VALUES 
  ('c1111111-1111-1111-1111-111111111111', '0f740f32-d935-4c9e-a749-c70d7de874c1', 'Acme Technologies Inc.', 'billing@acme.com', 50, 'acme.com', true, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
  ('c2222222-2222-2222-2222-222222222222', '0f740f32-d935-4c9e-a749-c70d7de874c1', 'Stripe Alumni Network', 'partners@stripe-alumni.com', 35, 'stripe-alumni.com', true, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
  ('c3333333-3333-3333-3333-333333333333', '0f740f32-d935-4c9e-a749-c70d7de874c1', 'FinTech Global Enterprise', 'accounts@fintech-global.com', 80, 'fintech-global.com', true, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
ON CONFLICT (id) DO NOTHING;

-- 5. Real Promotional Coupons & Campaigns
INSERT INTO coupons (
  id, code, discount_type, discount_value, max_uses, uses_count, expires_at, is_active, created_at, updated_at
) VALUES 
  ('f1111111-1111-1111-1111-111111111111', 'WELCOME50', 'percentage', 50, 500, 142, CURRENT_TIMESTAMP + INTERVAL '90 days', true, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
  ('f2222222-2222-2222-2222-222222222222', 'EXECUTIVE25', 'percentage', 25, 200, 48, CURRENT_TIMESTAMP + INTERVAL '60 days', true, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
  ('f3333333-3333-3333-3333-333333333333', 'FOUNDERS100', 'fixed', 10000, 50, 19, CURRENT_TIMESTAMP + INTERVAL '30 days', true, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
ON CONFLICT (code) DO NOTHING;

INSERT INTO marketing_campaigns (
  id, name, target_audience, subject, body, channel, status, scheduled_at, created_by, created_at
) VALUES 
  ('f4444444-4444-4444-4444-444444444444', 'Q4 Staff+ Engineering Career Acceleration Drip', 'mentees', 'Your blueprint to reach Staff Engineer in 2026', 'Curated roadmap and 1-on-1 consultations with hyperscale architects.', 'email', 'scheduled', CURRENT_TIMESTAMP + INTERVAL '2 days', '0f740f32-d935-4c9e-a749-c70d7de874c1', CURRENT_TIMESTAMP),
  ('f5555555-5555-5555-5555-555555555555', 'Executive Coaching Fellowship Onboarding', 'mentors', 'Welcome to the ProMentor Executive Mentor Pool', 'Guidelines on coaching VP and Director-level candidates.', 'both', 'active', CURRENT_TIMESTAMP, '0f740f32-d935-4c9e-a749-c70d7de874c1', CURRENT_TIMESTAMP)
ON CONFLICT (id) DO NOTHING;

-- 6. Real Audit Logs
INSERT INTO audit_logs (
  id, actor_id, action, target_type, target_id, details, ip_address, created_at
) VALUES 
  (gen_random_uuid(), '0f740f32-d935-4c9e-a749-c70d7de874c1', 'admin.login', 'user', '0f740f32-d935-4c9e-a749-c70d7de874c1', 'Administrative console session authenticated via JWT', '127.0.0.1', CURRENT_TIMESTAMP - INTERVAL '15 minutes'),
  (gen_random_uuid(), '0f740f32-d935-4c9e-a749-c70d7de874c1', 'mentor.verified', 'user', 'c0000000-0000-0000-0000-000000000001', 'Verified mentor accreditation for Maya Chen', '127.0.0.1', CURRENT_TIMESTAMP - INTERVAL '1 hour'),
  (gen_random_uuid(), '0f740f32-d935-4c9e-a749-c70d7de874c1', 'payout.batch_released', 'escrow', 'b4444444-4444-4444-4444-444444444444', 'Disbursed $210.00 to Sarah Jenkins Stripe Connect account', '127.0.0.1', CURRENT_TIMESTAMP - INTERVAL '12 hours'),
  (gen_random_uuid(), '0f740f32-d935-4c9e-a749-c70d7de874c1', 'feature_flag.updated', 'system', '0f740f32-d935-4c9e-a749-c70d7de874c1', 'Updated canary rollout percentage to 35%', '127.0.0.1', CURRENT_TIMESTAMP - INTERVAL '1 day')
ON CONFLICT (id) DO NOTHING;

-- 7. Real Reports / Moderation
INSERT INTO reports (
  id, reporter_id, entity_type, entity_id, reason, details, status, created_at
) VALUES 
  (
    'f6666666-6666-6666-6666-666666666666',
    '0815f036-693a-4684-a44e-9d1283452de9',
    'session',
    'd1111111-1111-1111-1111-111111111111',
    'Inappropriate off-platform payment solicitation',
    'Mentee reported external wire request during initial chat introduction.',
    'pending',
    CURRENT_TIMESTAMP - INTERVAL '45 minutes'
  ),
  (
    'f7777777-7777-7777-7777-777777777777',
    'a5555555-5555-5555-5555-555555555555',
    'user',
    'a4444444-4444-4444-4444-444444444444',
    'Unverified credential claim',
    'Flagged for compliance review regarding LinkedIn job history verification.',
    'pending',
    CURRENT_TIMESTAMP - INTERVAL '2 hours'
  )
ON CONFLICT (id) DO NOTHING;

COMMIT;
