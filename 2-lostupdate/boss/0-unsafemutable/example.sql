BEGIN;

SELECT health
FROM bosses
WHERE id = 1;

-- The application calculates the new health from the value it read.
UPDATE bosses
SET health = :new_health
WHERE id = 1;

COMMIT;
