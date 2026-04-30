package dbrepo

import (
	"context"
	"time"

	"github.com/gofrs/uuid/v5"
	"gitlab.com/fsfg/bed-and-breakfast/internal/models"
)

// InsertReservation inserts a reservation into the database
func (m *postgresDBRepo) InsertReservation(res models.Reservation) (uuid.UUID, error) {
	ctx, cancel := context.WithTimeout(
		context.Background(),
		3*time.Second,
	)
	defer cancel()

	var newID uuid.UUID

	stmt := `
	INSERT INTO reservations
	(first_name, last_name, email, phone, start_date, end_date, room_id)
	VALUES ($1, $2, $3, $4, $5, $6, $7)
	RETURNING id
	`

	err := m.DB.QueryRowContext(
		ctx,
		stmt,
		res.FirstName,
		res.LastName,
		res.Email,
		res.Phone,
		res.StartDate,
		res.EndDate,
		res.RoomID,
		// created_at and updated_at are assumed to be handled by PostgreSQL
	).Scan(&newID)
	if err != nil {
		return uuid.UUID{}, err
	}

	return newID, nil
}

// InsertRoomRestriction inserts a room restriction into the database
func (m *postgresDBRepo) InsertRoomRestriction(rr models.RoomRestriction) error {
	ctx, cancel := context.WithTimeout(
		context.Background(),
		3*time.Second,
	)
	defer cancel()

	stmt := `
	INSERT INTO room_restrictions
	(start_date, end_date, room_id, reservation_id, restriction_id)
	VALUES ($1, $2, $3, $4, $5)
	RETURNING id
	`

	_, err := m.DB.ExecContext(
		ctx,
		stmt,
		rr.StartDate,
		rr.EndDate,
		rr.RoomID,
		rr.ReservationID,
		rr.RestrictionID,
	)
	if err != nil {
		return err
	}

	return nil
}

// SearchAvailabilityByDatesByRoomID returns true if availability exists for roomID, else false
func (m *postgresDBRepo) SearchAvailabilityByDatesByRoomID(start, end time.Time, roomID uuid.UUID) (bool, error) {
	ctx, cancel := context.WithTimeout(
		context.Background(),
		3*time.Second,
	)
	defer cancel()

	var numRows int

	stmt := `
	SELECT count(id)
	FROM room_restrictions
	WHERE room_id = $1 AND $2 < end_date AND $3 > start_date;
	`

	err := m.DB.QueryRowContext(
		ctx, stmt, roomID, start, end,
	).Scan(&numRows)
	if err != nil {
		return false, err
	}

	if numRows == 0 {
		return true, nil
	}

	return false, nil
}

// SearchAvailabilityForAllRooms returns a slice of avalilable rooms if any for given date range
func (m *postgresDBRepo) SearchAvailabilityForAllRooms(start, end time.Time) ([]models.Room, error) {
	ctx, cancel := context.WithTimeout(
		context.Background(),
		3*time.Second,
	)
	defer cancel()

	var rooms []models.Room

	query := `
	SELECT r.id, r.room_name
	FROM rooms r
	WHERE r.id NOT IN (
		SELECT room_id
		FROM room_restrictions rr
		WHERE $1 < rr.end_date AND $2 > rr.start_date
	);
	`

	rows, err := m.DB.QueryContext(ctx, query, start, end)
	if err != nil {
		return rooms, err
	}

	for rows.Next() {
		var room models.Room
		err = rows.Scan(&room.ID, &room.RoomName)
		if err != nil {
			return rooms, err
		}
		rooms = append(rooms, room)
	}

	if err != nil {
		return rooms, err
	}

	return rooms, nil
}

// GetRoomByID gets the room by ID
func (m *postgresDBRepo) GetRoomByID(roomID uuid.UUID) (models.Room, error) {
	ctx, cancel := context.WithTimeout(
		context.Background(),
		3*time.Second,
	)
	defer cancel()

	var room models.Room

	query := `
	SELECT r.id, r.room_name
	FROM rooms r
	WHERE r.id = $1;
	`

	rows := m.DB.QueryRowContext(ctx, query, roomID)
	err := rows.Scan(&room.ID, &room.RoomName)
	if err != nil {
		return room, err
	}

	// TODO: what if got no result?

	return room, nil
}
