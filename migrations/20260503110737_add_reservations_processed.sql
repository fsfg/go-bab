-- +goose Up
ALTER TABLE reservations
ADD COLUMN "processed" BOOLEAN DEFAULT FALSE;

-- +goose Down
ALTER TABLE reservations
DROP COLUMN "processed";
