SELECT health
FROM bosses
WHERE id = 1;

UPDATE bosses
SET health = :new_health
WHERE id = 1
  AND health = :health_read;

-- If zero rows were updated, read the latest state and retry.
