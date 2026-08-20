-- A single queue consumer executes each command sequentially.
UPDATE bosses
SET health = health + :amount
WHERE id = 1;
