package dbrepo

import (
	"context"
	"errors"
	"time"

	"github.com/gofrs/uuid/v5"
	"gitlab.com/fsfg/bed-and-breakfast/internal/models"
	"golang.org/x/crypto/bcrypt"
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

	query := `
	INSERT INTO room_restrictions
	`

	var args []any
	if !rr.ReservationID.IsNil() {
		query = query + `
		(start_date, end_date, room_id, reservation_id)
		VALUES ($1, $2, $3, $4)
		`
		args = []any{rr.StartDate,
			rr.EndDate,
			rr.RoomID,
			rr.ReservationID,
		}
	} else {
		query = query + `
		(start_date, end_date, room_id)
		VALUES ($1, $2, $3)
		`
		args = []any{rr.StartDate,
			rr.EndDate,
			rr.RoomID,
		}
	}

	_, err := m.DB.ExecContext(
		ctx,
		query,
		args...,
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

func (m *postgresDBRepo) GetUserByID(userID uuid.UUID) (models.User, error) {
	ctx, cancel := context.WithTimeout(
		context.Background(),
		3*time.Second,
	)
	defer cancel()

	query := `
	SELECT id, first_name, last_name, email, access_level
	FROM users
	WHERE id = $1;
	`
	var user models.User

	if err := m.DB.QueryRowContext(ctx, query, userID).Scan(
		&user.ID,
		&user.ID,
		&user.FirstName,
		&user.LastName,
		&user.Email,
		&user.AccessLevel,
	); err != nil {
		return user, err
	}

	return user, nil
}

func (m *postgresDBRepo) UpdateUser(user models.User) (models.User, error) {
	ctx, cancel := context.WithTimeout(
		context.Background(),
		3*time.Second,
	)
	defer cancel()

	query := `
	UPDATE users
	SET first_name = $2, last_name = $3, email = $4, access_level = $5
	WHERE id = $1
	RETURNING id, first_name, last_name, email, access_level;
	`

	var updatedUser models.User

	if err := m.DB.QueryRowContext(
		ctx,
		query,
		user.ID,
		user.FirstName,
		user.LastName,
		user.Email,
		user.AccessLevel,
	).Scan(
		&updatedUser.ID,
		&updatedUser.FirstName,
		&updatedUser.LastName,
		&updatedUser.Email,
		&updatedUser.AccessLevel,
	); err == nil {
		return updatedUser, err
	}

	return updatedUser, nil
}

// Authenticate authenticates a user
func (m *postgresDBRepo) Authenticate(email, testPassword string) (uuid.UUID, string, error) {
	ctx, cancel := context.WithTimeout(
		context.Background(),
		3*time.Second,
	)
	defer cancel()

	var id uuid.UUID
	var hashedPassword string

	query := `
	SELECT id, hashed_password
	FROM users
	WHERE email = $1;
	`

	if err := m.DB.QueryRowContext(ctx, query, email).Scan(
		&id,
		&hashedPassword,
	); err != nil {
		return uuid.UUID{}, "", err
	}

	err := bcrypt.CompareHashAndPassword(
		[]byte(hashedPassword),
		[]byte(testPassword),
	)
	if err == bcrypt.ErrMismatchedHashAndPassword {
		return uuid.UUID{}, "", errors.New("incorrect password")
	} else if err != nil {
		return uuid.UUID{}, "", err
	}

	return id, hashedPassword, nil
}

func (m *postgresDBRepo) ListReservations(params struct {
	NewOnly bool
}) ([]models.Reservation, error) {
	ctx, cancel := context.WithTimeout(
		context.Background(),
		3*time.Second,
	)
	defer cancel()

	var reservations []models.Reservation

	// TODO: add pagination
	query := `
	SELECT
		r.id, r.first_name, r.last_name, r.email, r.phone,
		r.start_date, r.end_date, r.room_id,
		r.created_at, r.updated_at, r.processed,
		rm.id, rm.room_name
	FROM reservations r
	LEFT JOIN rooms rm ON (r.room_id = rm.id)
	`
	if params.NewOnly {
		query = query + ` WHERE NOT r.processed`
	}
	query = query + ` ORDER BY r.start_date ASC;`

	rows, err := m.DB.QueryContext(ctx, query)
	if err != nil {
		return reservations, err
	}
	defer rows.Close()

	for rows.Next() {
		var reservation models.Reservation
		if err = rows.Scan(
			&reservation.ID,
			&reservation.FirstName,
			&reservation.LastName,
			&reservation.Email,
			&reservation.Phone,
			&reservation.StartDate,
			&reservation.EndDate,
			&reservation.RoomID,
			&reservation.CreatedAt,
			&reservation.UpdatedAt,
			&reservation.Processed,
			&reservation.Room.ID,
			&reservation.Room.RoomName,
		); err != nil {
			return reservations, err
		}
		reservations = append(reservations, reservation)
	}
	if err == rows.Err() {
		return reservations, err
	}

	return reservations, nil
}

func (m *postgresDBRepo) GetReservationByID(reservationID uuid.UUID) (models.Reservation, error) {
	ctx, cancel := context.WithTimeout(
		context.Background(),
		3*time.Second,
	)
	defer cancel()

	var reservation models.Reservation

	query := `
	SELECT
		r.id, r.first_name, r.last_name, r.email, r.phone,
		r.start_date, r.end_date, r.room_id,
		r.created_at, r.updated_at, r.processed,
		rm.id, rm.room_name
	FROM reservations r
	LEFT JOIN rooms rm ON (r.room_id = rm.id)
	WHERE r.id = $1;
	`

	if err := m.DB.QueryRowContext(ctx, query, reservationID).Scan(
		&reservation.ID,
		&reservation.FirstName,
		&reservation.LastName,
		&reservation.Email,
		&reservation.Phone,
		&reservation.StartDate,
		&reservation.EndDate,
		&reservation.RoomID,
		&reservation.CreatedAt,
		&reservation.UpdatedAt,
		&reservation.Processed,
		&reservation.Room.ID,
		&reservation.Room.RoomName,
	); err != nil {
		return reservation, err
	}

	return reservation, nil
}

func (m *postgresDBRepo) UpdateReservation(reservation models.Reservation) error {
	ctx, cancel := context.WithTimeout(
		context.Background(),
		3*time.Second,
	)
	defer cancel()

	query := `
	UPDATE reservations
	SET first_name = $2, last_name = $3, email = $4, phone = $5
	WHERE id = $1;
	`

	if _, err := m.DB.ExecContext(
		ctx,
		query,
		reservation.ID,
		reservation.FirstName,
		reservation.LastName,
		reservation.Email,
		reservation.Phone,
	); err == nil {
		return err
	}

	return nil
}

func (m *postgresDBRepo) DeleteReservation(reservationID uuid.UUID) error {
	ctx, cancel := context.WithTimeout(
		context.Background(),
		3*time.Second,
	)
	defer cancel()

	query := `
	DELETE FROM reservations
	WHERE id = $1;
	`

	if _, err := m.DB.ExecContext(
		ctx,
		query,
		reservationID,
	); err == nil {
		return err
	}

	return nil
}

// ChangeReservationState updates Reservations.Processed
func (m *postgresDBRepo) ChangeReservationState(reservationID uuid.UUID, processed bool) error {
	ctx, cancel := context.WithTimeout(
		context.Background(),
		3*time.Second,
	)
	defer cancel()

	query := `
	UPDATE reservations
	SET processed = $2
	WHERE id = $1;
	`

	if _, err := m.DB.ExecContext(
		ctx,
		query,
		reservationID,
		processed,
	); err == nil {
		return err
	}

	return nil
}

func (m *postgresDBRepo) ListRooms() ([]models.Room, error) {
	ctx, cancel := context.WithTimeout(
		context.Background(),
		3*time.Second,
	)
	defer cancel()

	var rooms []models.Room

	query := `
	SELECT id, room_name
	FROM rooms
	ORDER BY room_name;`

	rows, err := m.DB.QueryContext(ctx, query)
	if err != nil {
		return rooms, err
	}
	defer rows.Close()

	for rows.Next() {
		var room models.Room
		if err = rows.Scan(
			&room.ID,
			&room.RoomName,
		); err != nil {
			return rooms, err
		}
		rooms = append(rooms, room)
	}
	if err == rows.Err() {
		return rooms, err
	}

	return rooms, nil
}

func (m *postgresDBRepo) GetRestrictionsForRoomByDate(
	roomID uuid.UUID,
	start, end time.Time,
) ([]models.RoomRestriction, error) {
	ctx, cancel := context.WithTimeout(
		context.Background(),
		3*time.Second,
	)
	defer cancel()

	var roomRestrictions []models.RoomRestriction

	query := `
	SELECT
		id,
		start_date,
		end_date,
		-- requires "uuid-ossp" extension to be enavled
		COALESCE(reservation_id, uuid_nil()),
		room_id
	FROM room_restrictions
	WHERE
		room_id = $1 AND $2 <= end_date AND $3 >= start_date;
	`

	rows, err := m.DB.QueryContext(
		ctx,
		query,
		roomID,
		start,
		end,
	)
	if err != nil {
		return roomRestrictions, err
	}
	defer rows.Close()

	for rows.Next() {
		var rr models.RoomRestriction
		if err = rows.Scan(
			&rr.ID,
			&rr.StartDate,
			&rr.EndDate,
			&rr.ReservationID,
			&rr.RoomID,
		); err != nil {
			return roomRestrictions, err
		}
		roomRestrictions = append(roomRestrictions, rr)
	}
	if err == rows.Err() {
		return roomRestrictions, err
	}

	return roomRestrictions, nil
}

func (m *postgresDBRepo) DeleteRoomRestriction(id uuid.UUID) error {
	ctx, cancel := context.WithTimeout(
		context.Background(),
		3*time.Second,
	)
	defer cancel()

	query := `
	DELETE FROM room_restrictions
	WHERE id = $1;
	`

	if _, err := m.DB.ExecContext(
		ctx,
		query,
		id,
	); err == nil {
		return err
	}

	return nil
}
