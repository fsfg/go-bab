-- +goose Up
CREATE TABLE users (
    id              UUID            DEFAULT gen_random_uuid()  PRIMARY KEY,
    first_name      VARCHAR(255)    NOT NULL,
    last_name       VARCHAR(255)    NOT NULL,
    email           VARCHAR(255)    NOT NULL UNIQUE,
    hashed_password VARCHAR(60)     NOT NULL,
    access_level    INT             NOT NULL DEFAULT 1,

    created_at      TIMESTAMP       NOT NULL DEFAULT (NOW() AT TIME ZONE 'UTC'),
    updated_at      TIMESTAMP       NOT NULL DEFAULT (NOW() AT TIME ZONE 'UTC')
);

-- Attach `set_updated_at` to the table
CREATE TRIGGER trg_users_updated_at
BEFORE UPDATE ON "users"
FOR EACH ROW
EXECUTE FUNCTION set_updated_at();

-- +goose Down
DROP TRIGGER IF EXISTS trg_users_updated_at
ON "users"
CASCADE;

DROP TABLE "users";
