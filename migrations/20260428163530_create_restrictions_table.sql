-- +goose Up
CREATE TABLE restrictions (
    id                  UUID            DEFAULT gen_random_uuid()  PRIMARY KEY,
    restriction_name    VARCHAR(255)    NOT NULL UNIQUE,

    created_at          TIMESTAMP       NOT NULL DEFAULT (NOW() AT TIME ZONE 'UTC'),
    updated_at          TIMESTAMP       NOT NULL DEFAULT (NOW() AT TIME ZONE 'UTC')
);

-- Attach `set_updated_at` to the table
CREATE TRIGGER trg_restrictions_updated_at
BEFORE UPDATE ON "restrictions"
FOR EACH ROW
EXECUTE FUNCTION set_updated_at();

-- +goose Down
DROP TRIGGER IF EXISTS trg_restrictions_updated_at
ON "restrictions"
CASCADE;

DROP TABLE "restrictions";
