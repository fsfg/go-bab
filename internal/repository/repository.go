// Package repository
package repository

import (
	"time"

	"github.com/gofrs/uuid/v5"
	"gitlab.com/fsfg/bed-and-breakfast/internal/models"
)

type DatabaseRepo interface {
	InsertReservation(models.Reservation) (uuid.UUID, error)
	InsertRoomRestriction(rr models.RoomRestriction) error
	SearchAvailabilityByDatesByRoomID(start, end time.Time, roomID uuid.UUID) (bool, error)
	SearchAvailabilityForAllRooms(start, end time.Time) ([]models.Room, error)
	GetRoomByID(roomID uuid.UUID) (models.Room, error)

	GetUserByID(userID uuid.UUID) (models.User, error)
	UpdateUser(user models.User) (models.User, error)
	Authenticate(email, testPassword string) (uuid.UUID, string, error)
	ListReservations(params struct {
		NewOnly bool
	}) ([]models.Reservation, error)
	GetReservationByID(reservationID uuid.UUID) (models.Reservation, error)
	UpdateReservation(reservation models.Reservation) error
	DeleteReservation(reservationID uuid.UUID) error
	ChangeReservationState(reservationID uuid.UUID, processed bool) error
	ListRooms() ([]models.Room, error)
	GetRestrictionsForRoomByDate(roomID uuid.UUID, start, end time.Time) ([]models.RoomRestriction, error)
	DeleteRoomRestriction(id uuid.UUID) error
}
