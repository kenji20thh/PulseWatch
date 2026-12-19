-- Fills ALL monitors of one user with 30 days of fake history, so the charts have data.
-- Seeded rows use region 'demo' so they are easy to remove.
--
-- Add data:    psql "$DATABASE_URL" -v email=you@example.com -f db/seed_demo.sql
-- Remove data: psql "$DATABASE_URL" -c "DELETE FROM check_results WHERE region = 'demo';"

INSERT INTO check_results (monitor_id, checked_at, success, status_code, response_ms, error_type, error_message, region)
SELECT m.id, g.t, g.ok,
       CASE WHEN g.ok THEN 200 ELSE 503 END,
       CASE WHEN g.ok THEN (120 + random() * 180 + CASE WHEN random() < 0.05 THEN 1500 ELSE 0 END)::int
            ELSE (50 + random() * 100)::int END,
       CASE WHEN g.ok THEN '' ELSE 'status' END,
       CASE WHEN g.ok THEN '' ELSE 'unexpected status code 503 (expected 200-299)' END,
       'demo'
FROM monitors m
JOIN users u ON u.id = m.user_id
CROSS JOIN LATERAL (
    SELECT t, random() > 0.03 AS ok
    FROM generate_series(NOW() - INTERVAL '30 days', NOW() - INTERVAL '10 minutes',
                         GREATEST(m.interval_seconds, 900) * INTERVAL '1 second') AS t
) g
WHERE u.email = :'email';
