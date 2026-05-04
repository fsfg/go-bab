-- +goose Up
CREATE TABLE reservations (
    id              UUID            DEFAULT gen_random_uuid()  PRIMARY KEY,
    first_name      VARCHAR(255)    NOT NULL,
    last_name       VARCHAR(255)    NOT NULL,
    email           VARCHAR(255)    NOT NULL,
    phone           VARCHAR(255),
    start_date      DATE            NOT NULL,
    end_date        DATE            NOT NULL,

    processed       BOOLEAN         NOT NULL DEFAULT FALSE,

    room_id         UUID            NOT NULL REFERENCES rooms(id)
        ON DELETE NO ACTION
        ON UPDATE CASCADE,

    created_at      TIMESTAMP       NOT NULL DEFAULT (NOW() AT TIME ZONE 'UTC'),
    updated_at      TIMESTAMP       NOT NULL DEFAULT (NOW() AT TIME ZONE 'UTC')
);

-- Attach `set_updated_at` to the table
CREATE TRIGGER trg_reservations_updated_at
BEFORE UPDATE ON "reservations"
FOR EACH ROW
EXECUTE FUNCTION set_updated_at();

-- +goose Down
DROP TRIGGER IF EXISTS trg_reservations_updated_at
ON "reservations"
CASCADE;

DROP TABLE "reservations";
