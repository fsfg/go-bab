-- +goose Up
-- Create reusable trigger function `set_updated_at`
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION set_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW() AT TIME ZONE 'UTC';
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

CREATE EXTENSION IF NOT EXISTS "uuid-ossp";


-- +goose Down
DROP FUNCTION IF EXISTS set_updated_at() CASCADE ;

DROP EXTENSION IF EXISTS "uuid-ossp";
