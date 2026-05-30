package dbrepo

import (
	"errors"
	"log"
	"time"

	"github.com/gofrs/uuid/v5"
	"gitlab.com/fsfg/bed-and-breakfast/internal/models"
)

func (m *testDBRepo) InsertReservation(res models.Reservation) (uuid.UUID, error) {
	if res.RoomID.IsNil() {
		return uuid.UUID{}, errors.New("error")
	}

	result, err := uuid.NewV4()
	if err != nil {
		log.Fatal(err)
	}
	return result, nil
}

func (m *testDBRepo) InsertRoomRestriction(rr models.RoomRestriction) error {
	return nil
}

func (m *testDBRepo) SearchAvailabilityByDatesByRoomID(start, end time.Time, roomID uuid.UUID) (bool, error) {
	if roomID.IsNil() {
		return false, nil

	}
	return true, nil
}

func (m *testDBRepo) SearchAvailabilityForAllRooms(start, end time.Time) ([]models.Room, error) {
	return []models.Room{}, nil
}

func (m *testDBRepo) GetRoomByID(roomID uuid.UUID) (models.Room, error) {
	var room models.Room
	if roomID.IsNil() {
		return room, errors.New("error")
	}
	return room, nil
}

func (m *testDBRepo) GetUserByID(userID uuid.UUID) (models.User, error) {
	var user models.User

	return user, nil
}

func (m *testDBRepo) UpdateUser(user models.User) (models.User, error) {
	var updatedUser models.User

	return updatedUser, nil
}

// Authenticate authenticates a user
func (m *testDBRepo) Authenticate(email, testPassword string) (uuid.UUID, string, error) {

	var id uuid.UUID
	var hashedPassword string

	return id, hashedPassword, nil
}

func (m *testDBRepo) ListReservations(params struct {
	NewOnly bool
}) ([]models.Reservation, error) {
	return []models.Reservation{}, nil
}

func (m *testDBRepo) GetReservationByID(reservationID uuid.UUID) (models.Reservation, error) {
	return models.Reservation{}, nil
}

func (m *testDBRepo) UpdateReservation(reservation models.Reservation) error {
	return nil
}

func (m *testDBRepo) DeleteReservation(reservationID uuid.UUID) error {
	return nil
}

func (m *testDBRepo) ChangeReservationState(reservationID uuid.UUID, processed bool) error {
	return nil
}

func (m *testDBRepo) ListRooms() ([]models.Room, error) {
	return []models.Room{}, nil
}

func (m *testDBRepo) GetRestrictionsForRoomByDate(
	roomID uuid.UUID,
	start, end time.Time,
) ([]models.RoomRestriction, error) {
	return []models.RoomRestriction{}, nil
}

func (m *testDBRepo) DeleteRoomRestriction(id uuid.UUID) error {
	return nil
}
