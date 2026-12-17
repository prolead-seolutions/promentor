-- Seed one published masterclass when content_series is empty so /masterclasses is never empty on staging.
INSERT INTO content_series (id, author_id, title, description, slug, created_at, updated_at)
SELECT
  gen_random_uuid(),
  p.user_id,
  'Designing Zero-Data-Loss Distributed Systems',
  '{"category":"Distributed Systems","level":"Advanced","price":149,"description":"End-to-end architecture patterns for idempotent pipelines, backpressure, and high-availability consensus.","modules":[{"title":"Module 1: Replication & Consensus","lessons":[{"title":"Quorum reads and leader election","durationMinutes":25},{"title":"Idempotency keys and outbox pattern","durationMinutes":30}]},{"title":"Module 2: Observability & Recovery","lessons":[{"title":"Backpressure and dead-letter queues","durationMinutes":25}]}]}',
  'designing-zero-data-loss-distributed-systems',
  CURRENT_TIMESTAMP,
  CURRENT_TIMESTAMP
FROM profiles p
WHERE p.is_mentor_approved = true
  AND NOT EXISTS (SELECT 1 FROM content_series)
LIMIT 1;
