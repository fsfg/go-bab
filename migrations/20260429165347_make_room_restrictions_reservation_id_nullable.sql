-- +goose Up
ALTER TABLE room_restrictions
ALTER COLUMN "reservation_id"
DROP NOT NULL;

-- +goose Down
UPDATE room_restrictions
SET "reservation_id" = '--NOTSET--'
WHERE "reservation_id" IS NULL;

-- CAUTION: For large tables a direct SET NOT NULL can cause significant downtime
-- because it acquires an ACCESS EXCLUSIVE lock
-- which blocks the entire table (all reads and writes)
-- until the table scan is finished
ALTER TABLE room_restrictions
ALTER COLUMN "reservation_id"
SET NOT NULL;
