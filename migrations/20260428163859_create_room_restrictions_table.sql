-- +goose Up
CREATE TABLE room_restrictions (
    id              UUID        DEFAULT gen_random_uuid()  PRIMARY KEY,
    start_date      DATE        NOT NULL,
    end_date        DATE        NOT NULL,

    room_id         UUID        NOT NULL REFERENCES rooms(id)
        ON DELETE NO ACTION
        ON UPDATE CASCADE,
    reservation_id  UUID        NOT NULL REFERENCES reservations(id)
        ON DELETE CASCADE
        ON UPDATE CASCADE,
    restriction_id  UUID        NOT NULL REFERENCES restrictions(id)
        ON DELETE NO ACTION
        ON UPDATE CASCADE,

    created_at      TIMESTAMP   NOT NULL DEFAULT (NOW() AT TIME ZONE 'UTC'),
    updated_at      TIMESTAMP   NOT NULL DEFAULT (NOW() AT TIME ZONE 'UTC')
);

-- Attach `set_updated_at` to the table
CREATE TRIGGER trg_room_restrictions_updated_at
BEFORE UPDATE ON "room_restrictions"
FOR EACH ROW
EXECUTE FUNCTION set_updated_at();

-- +goose Down
DROP TRIGGER IF EXISTS trg_room_restrictions_updated_at
ON "room_restrictions"
CASCADE;

DROP TABLE "room_restrictions";
