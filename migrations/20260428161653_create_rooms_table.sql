-- +goose Up
CREATE TABLE rooms (
    id              UUID            DEFAULT gen_random_uuid()  PRIMARY KEY,
    room_name       VARCHAR(255)    NOT NULL,

    created_at      TIMESTAMP       NOT NULL DEFAULT (NOW() AT TIME ZONE 'UTC'),
    updated_at      TIMESTAMP       NOT NULL DEFAULT (NOW() AT TIME ZONE 'UTC')
);

-- Seed rooms
INSERT INTO
    rooms (id,room_name)
VALUES
	 ('010fd3c8-9d54-412b-b5b8-10055835d2f3'::uuid,'General''s Quaters'),
	 ('7ed0bb86-e96d-4a19-8c33-2e7a2a01e394'::uuid,'Major''s Suite');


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
