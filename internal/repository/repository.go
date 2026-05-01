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
}
