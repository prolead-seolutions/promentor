-- Seed script for ProMentor Live Production Database
-- Password for all seed accounts: ProMentorPassword123!
-- Hash: $2a$10$QstGBlcDVUU6FJdgT237negBtbIUIWmYVzEpSwylDOMpu00S3Okn2

BEGIN;

-- 1. Ensure Badges exist
INSERT INTO badges (id, name, description, icon, created_at)
VALUES 
  ('a0000000-0000-0000-0000-000000000001', 'Top Rated 2026', 'Maintained 4.9+ rating across 20+ verified sessions', 'award', CURRENT_TIMESTAMP),
  ('a0000000-0000-0000-0000-000000000002', 'System Architect', 'Demonstrated mastery in large-scale distributed systems and high-throughput design', 'cpu', CURRENT_TIMESTAMP),
  ('a0000000-0000-0000-0000-000000000003', 'AI Specialist', 'Expert practitioner in generative AI, foundation models, and vector embeddings', 'sparkles', CURRENT_TIMESTAMP),
  ('a0000000-0000-0000-0000-000000000004', '100+ Hours', 'Delivered over 100 hours of 1-on-1 career transformation sessions', 'clock', CURRENT_TIMESTAMP),
  ('a0000000-0000-0000-0000-000000000005', 'Security Champion', 'Certified excellence in application security, zero trust, and compliance', 'shield-check', CURRENT_TIMESTAMP)
ON CONFLICT (name) DO NOTHING;

-- 2. Super Admin User
INSERT INTO users (id, email, password_hash, role, is_active, is_mfa_enabled, created_at, updated_at)
VALUES 
  ('b0000000-0000-0000-0000-000000000001', 'admin@promentor.io', '$2a$10$QstGBlcDVUU6FJdgT237negBtbIUIWmYVzEpSwylDOMpu00S3Okn2', 'admin', true, false, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
ON CONFLICT (email) DO UPDATE SET role = 'admin', is_active = true;

INSERT INTO profiles (id, user_id, first_name, last_name, bio, avatar_url, industry, experience_level, skills, timezone, created_at, updated_at)
VALUES 
  (gen_random_uuid(), 'b0000000-0000-0000-0000-000000000001', 'Super', 'Admin', 'Platform Governance & Enterprise System Executive at ProMentor.', '/images/avatars/default.svg', 'Platform Engineering', 'Executive', 'Governance, Security, Architecture, DevOps', 'UTC', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
ON CONFLICT (user_id) DO UPDATE SET first_name = 'Super', last_name = 'Admin';

-- 3. Update Afari Samuel (Existing Mentor)
UPDATE profiles 
SET is_mentor_approved = true,
    is_accepting_mentees = true,
    first_name = 'Afari',
    last_name = 'Samuel',
    bio = 'Lead Cloud Architect & Principal Consultant specializing in high-throughput cloud infrastructure, Clean Architecture, and microservices.',
    avatar_url = '/images/avatars/default.svg',
    industry = 'Cloud & Infrastructure',
    experience_level = 'Lead',
    skills = 'AWS, Kubernetes, Go, Clean Architecture, Distributed Systems, Terraform',
    hourly_rate_cents = 21000,
    average_rating = 5.0,
    review_count = 28,
    timezone = 'America/New_York',
    languages = 'English'
WHERE user_id = '803107a6-93ab-4bdc-aa97-45ffe1ddd4e3';

-- 4. Seed Verified Mentors
-- Mentor A: Maya Chen
INSERT INTO users (id, email, password_hash, role, is_active, created_at, updated_at)
VALUES ('c0000000-0000-0000-0000-000000000001', 'maya.chen@example.com', '$2a$10$QstGBlcDVUU6FJdgT237negBtbIUIWmYVzEpSwylDOMpu00S3Okn2', 'mentor', true, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
ON CONFLICT (email) DO NOTHING;

INSERT INTO profiles (id, user_id, first_name, last_name, bio, avatar_url, industry, experience_level, skills, hourly_rate_cents, timezone, languages, average_rating, review_count, is_mentor_approved, is_accepting_mentees, created_at, updated_at)
VALUES (
  gen_random_uuid(),
  'c0000000-0000-0000-0000-000000000001',
  'Maya',
  'Chen',
  'Staff Distributed Systems Architect at hyperscale tech. Ex-Netflix, Ex-Uber. Passionate about event streaming, Kafka, consensus algorithms, and helping engineers transition to Staff+ roles.',
  '/images/avatars/default.svg',
  'Backend & Distributed Systems',
  'Staff Architect',
  'Distributed Systems, Go, Kafka, Kubernetes, Microservices, High Concurrency, Staff Leadership',
  24000,
  'America/Los_Angeles',
  'English, Mandarin',
  4.96,
  52,
  true,
  true,
  CURRENT_TIMESTAMP,
  CURRENT_TIMESTAMP
) ON CONFLICT (user_id) DO UPDATE SET is_mentor_approved = true, is_accepting_mentees = true, hourly_rate_cents = 24000;

-- Mentor B: Alex Rivera
INSERT INTO users (id, email, password_hash, role, is_active, created_at, updated_at)
VALUES ('c0000000-0000-0000-0000-000000000002', 'alex.rivera@example.com', '$2a$10$QstGBlcDVUU6FJdgT237negBtbIUIWmYVzEpSwylDOMpu00S3Okn2', 'mentor', true, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
ON CONFLICT (email) DO NOTHING;

INSERT INTO profiles (id, user_id, first_name, last_name, bio, avatar_url, industry, experience_level, skills, hourly_rate_cents, timezone, languages, average_rating, review_count, is_mentor_approved, is_accepting_mentees, created_at, updated_at)
VALUES (
  gen_random_uuid(),
  'c0000000-0000-0000-0000-000000000002',
  'Alex',
  'Rivera',
  'Principal AI Research Engineer focusing on Large Language Models, agentic workflows, fine-tuning, and production RAG infrastructure. Helping engineers build real-world AI applications.',
  '/images/avatars/default.svg',
  'Artificial Intelligence & MLOps',
  'Principal Engineer',
  'LLMs, PyTorch, LangChain, Vector Databases, Python, RAG, AI Agents, MLOps',
  26000,
  'America/New_York',
  'English, Spanish',
  4.98,
  64,
  true,
  true,
  CURRENT_TIMESTAMP,
  CURRENT_TIMESTAMP
) ON CONFLICT (user_id) DO UPDATE SET is_mentor_approved = true, is_accepting_mentees = true, hourly_rate_cents = 26000;

-- Mentor C: Sarah Jenkins
INSERT INTO users (id, email, password_hash, role, is_active, created_at, updated_at)
VALUES ('c0000000-0000-0000-0000-000000000003', 'sarah.jenkins@example.com', '$2a$10$QstGBlcDVUU6FJdgT237negBtbIUIWmYVzEpSwylDOMpu00S3Okn2', 'mentor', true, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
ON CONFLICT (email) DO NOTHING;

INSERT INTO profiles (id, user_id, first_name, last_name, bio, avatar_url, industry, experience_level, skills, hourly_rate_cents, timezone, languages, average_rating, review_count, is_mentor_approved, is_accepting_mentees, created_at, updated_at)
VALUES (
  gen_random_uuid(),
  'c0000000-0000-0000-0000-000000000003',
  'Sarah',
  'Jenkins',
  'VP of Product & Executive Coach. Built products reaching 40M+ active users. Specialist in product discovery, OKRs, team scaling, and VP-level career roadmapping.',
  '/images/avatars/default.svg',
  'Product Strategy & Leadership',
  'Executive VP',
  'Product Strategy, Growth, OKRs, Executive Coaching, User Research, Agile at Scale',
  19500,
  'Europe/London',
  'English',
  4.93,
  41,
  true,
  true,
  CURRENT_TIMESTAMP,
  CURRENT_TIMESTAMP
) ON CONFLICT (user_id) DO UPDATE SET is_mentor_approved = true, is_accepting_mentees = true, hourly_rate_cents = 19500;

-- Mentor D: Elena Rostova
INSERT INTO users (id, email, password_hash, role, is_active, created_at, updated_at)
VALUES ('c0000000-0000-0000-0000-000000000004', 'elena.rostova@example.com', '$2a$10$QstGBlcDVUU6FJdgT237negBtbIUIWmYVzEpSwylDOMpu00S3Okn2', 'mentor', true, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
ON CONFLICT (email) DO NOTHING;

INSERT INTO profiles (id, user_id, first_name, last_name, bio, avatar_url, industry, experience_level, skills, hourly_rate_cents, timezone, languages, average_rating, review_count, is_mentor_approved, is_accepting_mentees, created_at, updated_at)
VALUES (
  gen_random_uuid(),
  'c0000000-0000-0000-0000-000000000004',
  'Elena',
  'Rostova',
  'Staff Frontend Architect specializing in Angular, reactive state patterns, micro-frontends, WebGL, and web performance optimization for enterprise SaaS platforms.',
  '/images/avatars/default.svg',
  'Frontend Architecture',
  'Staff Architect',
  'Angular 18, TypeScript, RxJS, Clean Architecture, Performance, Design Systems, Micro-Frontends',
  18500,
  'Europe/Berlin',
  'English, German',
  4.97,
  58,
  true,
  true,
  CURRENT_TIMESTAMP,
  CURRENT_TIMESTAMP
) ON CONFLICT (user_id) DO UPDATE SET is_mentor_approved = true, is_accepting_mentees = true, hourly_rate_cents = 18500;

-- Mentor E: David Kim
INSERT INTO users (id, email, password_hash, role, is_active, created_at, updated_at)
VALUES ('c0000000-0000-0000-0000-000000000005', 'david.kim@example.com', '$2a$10$QstGBlcDVUU6FJdgT237negBtbIUIWmYVzEpSwylDOMpu00S3Okn2', 'mentor', true, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
ON CONFLICT (email) DO NOTHING;

INSERT INTO profiles (id, user_id, first_name, last_name, bio, avatar_url, industry, experience_level, skills, hourly_rate_cents, timezone, languages, average_rating, review_count, is_mentor_approved, is_accepting_mentees, created_at, updated_at)
VALUES (
  gen_random_uuid(),
  'c0000000-0000-0000-0000-000000000005',
  'David',
  'Kim',
  'Chief Information Security Officer & DevSecOps veteran. Helping cloud-native startups achieve SOC2, FedRAMP, and Zero-Trust architecture while maintaining high release velocity.',
  '/images/avatars/default.svg',
  'Security & DevSecOps',
  'CISO / Director',
  'Cloud Security, SOC2 Compliance, Zero Trust, IAM, Kubernetes Hardening, Threat Modeling',
  22500,
  'America/Chicago',
  'English, Korean',
  4.91,
  35,
  true,
  true,
  CURRENT_TIMESTAMP,
  CURRENT_TIMESTAMP
) ON CONFLICT (user_id) DO UPDATE SET is_mentor_approved = true, is_accepting_mentees = true, hourly_rate_cents = 22500;

-- 5. Award Badges to Mentors
INSERT INTO mentor_badges (id, mentor_id, badge_id, awarded_at)
VALUES
  (gen_random_uuid(), 'c0000000-0000-0000-0000-000000000001', 'a0000000-0000-0000-0000-000000000001', CURRENT_TIMESTAMP),
  (gen_random_uuid(), 'c0000000-0000-0000-0000-000000000001', 'a0000000-0000-0000-0000-000000000002', CURRENT_TIMESTAMP),
  (gen_random_uuid(), 'c0000000-0000-0000-0000-000000000002', 'a0000000-0000-0000-0000-000000000001', CURRENT_TIMESTAMP),
  (gen_random_uuid(), 'c0000000-0000-0000-0000-000000000002', 'a0000000-0000-0000-0000-000000000003', CURRENT_TIMESTAMP),
  (gen_random_uuid(), 'c0000000-0000-0000-0000-000000000003', 'a0000000-0000-0000-0000-000000000001', CURRENT_TIMESTAMP),
  (gen_random_uuid(), 'c0000000-0000-0000-0000-000000000003', 'a0000000-0000-0000-0000-000000000004', CURRENT_TIMESTAMP),
  (gen_random_uuid(), 'c0000000-0000-0000-0000-000000000004', 'a0000000-0000-0000-0000-000000000001', CURRENT_TIMESTAMP),
  (gen_random_uuid(), 'c0000000-0000-0000-0000-000000000005', 'a0000000-0000-0000-0000-000000000005', CURRENT_TIMESTAMP),
  (gen_random_uuid(), '803107a6-93ab-4bdc-aa97-45ffe1ddd4e3', 'a0000000-0000-0000-0000-000000000001', CURRENT_TIMESTAMP),
  (gen_random_uuid(), '803107a6-93ab-4bdc-aa97-45ffe1ddd4e3', 'a0000000-0000-0000-0000-000000000002', CURRENT_TIMESTAMP)
ON CONFLICT (mentor_id, badge_id) DO NOTHING;

-- 6. Seed Sessions for Jordan Miles ('0815f036-693a-4684-a44e-9d1283452de9')
INSERT INTO sessions (
  id, mentee_id, mentor_id, session_date, start_time, end_time, timezone, status, booking_status, meeting_link, created_at, updated_at
) VALUES 
  (
    'd0000000-0000-0000-0000-000000000001',
    '0815f036-693a-4684-a44e-9d1283452de9',
    'c0000000-0000-0000-0000-000000000001',
    CURRENT_DATE + INTERVAL '1 day',
    CURRENT_TIMESTAMP + INTERVAL '1 day',
    CURRENT_TIMESTAMP + INTERVAL '1 day' + INTERVAL '60 minutes',
    'America/New_York',
    'scheduled',
    'confirmed',
    'https://meet.promentor.io/room/sys-design-maya',
    CURRENT_TIMESTAMP,
    CURRENT_TIMESTAMP
  ),
  (
    'd0000000-0000-0000-0000-000000000002',
    '0815f036-693a-4684-a44e-9d1283452de9',
    'c0000000-0000-0000-0000-000000000002',
    CURRENT_DATE + INTERVAL '3 days',
    CURRENT_TIMESTAMP + INTERVAL '3 days',
    CURRENT_TIMESTAMP + INTERVAL '3 days' + INTERVAL '60 minutes',
    'America/New_York',
    'scheduled',
    'confirmed',
    'https://meet.promentor.io/room/ai-agents-alex',
    CURRENT_TIMESTAMP,
    CURRENT_TIMESTAMP
  ),
  (
    'd0000000-0000-0000-0000-000000000003',
    '0815f036-693a-4684-a44e-9d1283452de9',
    '803107a6-93ab-4bdc-aa97-45ffe1ddd4e3',
    CURRENT_DATE - INTERVAL '2 days',
    CURRENT_TIMESTAMP - INTERVAL '2 days',
    CURRENT_TIMESTAMP - INTERVAL '2 days' + INTERVAL '60 minutes',
    'America/New_York',
    'completed',
    'confirmed',
    'https://meet.promentor.io/room/cloud-arch-afari',
    CURRENT_TIMESTAMP,
    CURRENT_TIMESTAMP
  )
ON CONFLICT (id) DO NOTHING;

-- Session Agendas
INSERT INTO session_agendas (id, session_id, title, created_at)
VALUES 
  ('e0000000-0000-0000-0000-000000000001', 'd0000000-0000-0000-0000-000000000001', 'Distributed Consensus & Kafka Partitioning Deep Dive', CURRENT_TIMESTAMP)
ON CONFLICT (id) DO NOTHING;

INSERT INTO session_agenda_items (id, agenda_id, title, duration_mins, is_completed, item_order, created_at)
VALUES
  (gen_random_uuid(), 'e0000000-0000-0000-0000-000000000001', 'Architecture Review of Current Sharding Strategy', 15, false, 1, CURRENT_TIMESTAMP),
  (gen_random_uuid(), 'e0000000-0000-0000-0000-000000000001', 'Raft Consensus vs Paxos in Production Clusters', 25, false, 2, CURRENT_TIMESTAMP),
  (gen_random_uuid(), 'e0000000-0000-0000-0000-000000000001', 'Live Code & Performance Benchmarking', 20, false, 3, CURRENT_TIMESTAMP)
ON CONFLICT DO NOTHING;

-- Session Notes
INSERT INTO session_notes (id, session_id, author_id, content, created_at, updated_at)
VALUES
  (gen_random_uuid(), 'd0000000-0000-0000-0000-000000000003', '803107a6-93ab-4bdc-aa97-45ffe1ddd4e3', 'Jordan has great foundations in Go concurrency. Recommended focusing on clean hex architecture boundaries and outbox pattern for transactional consistency.', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
ON CONFLICT DO NOTHING;

-- 7. Reviews
INSERT INTO reviews (
  id, session_id, reviewer_id, reviewee_id, rating, rating_communication, rating_expertise, rating_preparedness, rating_value, comment, is_verified, created_at, updated_at
) VALUES 
  (
    'f0000000-0000-0000-0000-000000000001',
    'd0000000-0000-0000-0000-000000000003',
    '0815f036-693a-4684-a44e-9d1283452de9',
    '803107a6-93ab-4bdc-aa97-45ffe1ddd4e3',
    5, 5, 5, 5, 5,
    'Exceptional mentorship session with Afari! The insights on Clean Architecture and decoupling domain models from infrastructure gave me clear guidance for our production redesign.',
    true,
    CURRENT_TIMESTAMP,
    CURRENT_TIMESTAMP
  )
ON CONFLICT (id) DO NOTHING;

-- 8. Technical Content & Blueprints
INSERT INTO content (
  id, author_id, title, body, type, category, tags, likes_count, created_at, updated_at
) VALUES 
  (
    gen_random_uuid(),
    'c0000000-0000-0000-0000-000000000001',
    'Designing Zero-Data-Loss Kafka Streaming Pipelines at 1M+ RPS',
    'A comprehensive engineering blueprint exploring idempotent producers, transactional consumers, consumer lag alerting, and dead-letter queue architectures for high-throughput platforms.',
    'article',
    'System Architecture',
    'Kafka, Distributed Systems, Go, Concurrency',
    142,
    CURRENT_TIMESTAMP,
    CURRENT_TIMESTAMP
  ),
  (
    gen_random_uuid(),
    'c0000000-0000-0000-0000-000000000002',
    'Production RAG: Multi-Vector Retrieval, HyDE, and Re-Ranking in Practice',
    'Lessons learned deploying production Retrieval-Augmented Generation across 10M+ documents: chunking strategies, pgvector HNSW indexing, and cross-encoder re-ranking for ultra-precise answers.',
    'guide',
    'Artificial Intelligence',
    'AI, RAG, pgvector, Python, LLMs',
    215,
    CURRENT_TIMESTAMP,
    CURRENT_TIMESTAMP
  ),
  (
    gen_random_uuid(),
    'c0000000-0000-0000-0000-000000000004',
    'Mastering Angular 18 Signals & Clean Reactive Domain Architecture',
    'How to architect high-performance enterprise Angular applications using pure domain repositories, signal inputs/outputs, zoneless change detection, and modern UI tokens.',
    'article',
    'Frontend Engineering',
    'Angular, TypeScript, Signals, Clean Architecture',
    188,
    CURRENT_TIMESTAMP,
    CURRENT_TIMESTAMP
  )
ON CONFLICT DO NOTHING;

-- 9. Study Circles
INSERT INTO study_circles (
  id, name, topic, description, max_members, creator_id, is_private, created_at
) VALUES 
  (
    gen_random_uuid(),
    'Distributed Systems & Consensus Reading Group',
    'Distributed Systems',
    'Weekly hands-on paper reading group analyzing Paxos, Raft, CockroachDB, and modern state machine replication protocols.',
    12,
    'c0000000-0000-0000-0000-000000000001',
    false,
    CURRENT_TIMESTAMP
  ),
  (
    gen_random_uuid(),
    'Autonomous AI Agents & Multi-Agent Orchestration',
    'Artificial Intelligence',
    'Deep dive into LangGraph, AutoGen, tool calling, and evaluation pipelines for production-ready AI agents.',
    15,
    'c0000000-0000-0000-0000-000000000002',
    false,
    CURRENT_TIMESTAMP
  )
ON CONFLICT DO NOTHING;

-- 10. Session Packages
INSERT INTO session_packages (
  id, mentor_id, title, description, session_count, price_cents, currency, validity_days, is_active, created_at, updated_at
) VALUES 
  (
    gen_random_uuid(),
    'c0000000-0000-0000-0000-000000000001',
    'Staff Engineer Systems Mastery (5 Sessions)',
    'Five structured 60-minute deep-dive sessions covering system design, architectural decision records, concurrency bottlenecks, and leadership positioning.',
    5,
    99000,
    'USD',
    90,
    true,
    CURRENT_TIMESTAMP,
    CURRENT_TIMESTAMP
  ),
  (
    gen_random_uuid(),
    'c0000000-0000-0000-0000-000000000002',
    'AI Engineering Transformation Bundle (4 Sessions)',
    'Comprehensive 4-session mentorship package covering RAG implementation, prompt engineering, agent frameworks, and cloud deployment.',
    4,
    89000,
    'USD',
    60,
    true,
    CURRENT_TIMESTAMP,
    CURRENT_TIMESTAMP
  )
ON CONFLICT DO NOTHING;

-- 11. Goal Tasks for Jordan Miles
INSERT INTO goal_tasks (
  id, session_id, mentee_id, mentor_id, title, description, status, due_date, mentor_feedback, created_at, updated_at
) VALUES 
  (
    gen_random_uuid(),
    'd0000000-0000-0000-0000-000000000001',
    '0815f036-693a-4684-a44e-9d1283452de9',
    'c0000000-0000-0000-0000-000000000001',
    'Draft System Architecture Diagram for Distributed Cache Invalidation',
    'Create a C4 architecture diagram showing the invalidation flow between Redis clusters and Kafka change-data-capture topics.',
    'in_progress',
    CURRENT_TIMESTAMP + INTERVAL '5 days',
    'Review the cache-aside vs write-through patterns before final submission.',
    CURRENT_TIMESTAMP,
    CURRENT_TIMESTAMP
  ),
  (
    gen_random_uuid(),
    'd0000000-0000-0000-0000-000000000003',
    '0815f036-693a-4684-a44e-9d1283452de9',
    '803107a6-93ab-4bdc-aa97-45ffe1ddd4e3',
    'Implement Repository Pattern with Domain Separation',
    'Refactor the user data layer to strictly enforce domain model contracts without leaky ORM abstractions.',
    'completed',
    CURRENT_TIMESTAMP - INTERVAL '1 day',
    'Excellent clean separation of concerns and testability!',
    CURRENT_TIMESTAMP,
    CURRENT_TIMESTAMP
  )
ON CONFLICT DO NOTHING;

-- 12. Community Questions & Answers
INSERT INTO questions (
  id, author_id, title, body, tags, upvotes, created_at, updated_at
) VALUES 
  (
    gen_random_uuid(),
    '0815f036-693a-4684-a44e-9d1283452de9',
    'How to handle dual-write consistency between Postgres and ElasticSearch without distributed locks?',
    'We currently write to Postgres and then publish an event to sync with ElasticSearch. In network partitions, events are sometimes lost or out-of-order. What is the recommended production pattern?',
    'Postgres, ElasticSearch, Architecture, OutboxPattern',
    18,
    CURRENT_TIMESTAMP,
    CURRENT_TIMESTAMP
  )
ON CONFLICT DO NOTHING;

COMMIT;
