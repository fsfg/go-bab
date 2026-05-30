-- +goose Up
CREATE INDEX room_restrictions_start_date_end_date_idx
    ON room_restrictions("start_date", "end_date");

CREATE INDEX room_restrictions_room_id_idx
    ON room_restrictions("room_id");

CREATE INDEX room_restrictions_reservation_id_idx
    ON room_restrictions("reservation_id");

-- +goose Down
DROP INDEX room_restrictions_reservation_id_idx;
DROP INDEX room_restrictions_room_id_idx;
DROP INDEX room_restrictions_start_date_end_date_idx;
