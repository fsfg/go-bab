-- +goose Up
CREATE INDEX reservations_start_date_end_date_idx
    ON reservations("start_date", "end_date");

CREATE INDEX reservations_email_idx
    ON reservations("email");

CREATE INDEX reservations_last_name_idx
    ON reservations("last_name");

-- +goose Down
DROP INDEX reservations_last_name_idx;
DROP INDEX reservations_email_idx;
DROP INDEX reservations_start_date_end_date_idx;
