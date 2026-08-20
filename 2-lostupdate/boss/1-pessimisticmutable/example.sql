BEGIN;

SELECT health
FROM bosses
WHERE id = 1
FOR UPDATE;

-- The row remains locked while the application calculates the new health.
UPDATE bosses
SET health = :new_health
WHERE id = 1;

COMMIT;
