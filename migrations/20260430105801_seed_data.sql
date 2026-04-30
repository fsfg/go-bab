-- Seeds rooms and restrictions

-- +goose Up
INSERT INTO
    rooms (id,room_name)
VALUES
	 ('010fd3c8-9d54-412b-b5b8-10055835d2f3'::uuid,'General''s Quaters'),
	 ('7ed0bb86-e96d-4a19-8c33-2e7a2a01e394'::uuid,'Major''s Suite');

INSERT INTO
	restrictions (id,restriction_name)
VALUES
	 ('b805a109-2732-4a3f-95a5-92f99b4d6bb8'::uuid,'Reservation'),
	 ('09dabaab-f182-4113-a323-09750658d7bf'::uuid,'Owner Block');



-- +goose Down
DELETE FROM restrictions;
DELETE FROM rooms;
