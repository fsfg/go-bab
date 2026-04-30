-- +goose Up
CREATE TABLE rooms (
    id              UUID            DEFAULT gen_random_uuid()  PRIMARY KEY,
    room_name       VARCHAR(255)    NOT NULL,

    created_at      TIMESTAMP       NOT NULL DEFAULT (NOW() AT TIME ZONE 'UTC'),
    updated_at      TIMESTAMP       NOT NULL DEFAULT (NOW() AT TIME ZONE 'UTC')
);

-- Attach `set_updated_at` to the table
CREATE TRIGGER trg_rooms_updated_at
BEFORE UPDATE ON "rooms"
FOR EACH ROW
EXECUTE FUNCTION set_updated_at();

-- +goose Down
DROP TRIGGER IF EXISTS trg_rooms_updated_at
ON "rooms"
CASCADE;

DROP TABLE "rooms";
