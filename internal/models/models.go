package models

import (
	"errors"
	"time"

	"github.com/gofrs/uuid/v5"
	"gitlab.com/fsfg/bed-and-breakfast/internal/models/enums"
)

// User is the user model
type User struct {
	ID          uuid.UUID
	FirstName   string
	LastName    string
	Email       string
	Password    string // hashed_password
	AccessLevel int
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// Access maps access_level from database to enums.AccessLevel type
func (u *User) Access() (enums.AccessLevel, error) {
	switch u.AccessLevel {
	case 3:
		return enums.AccessLevelUser, nil
	case 2:
		return enums.AccessLevelStuff, nil
	case 1:
		return enums.AccessLevelAdmin, nil
	default:
		var unknown enums.AccessLevel
		return unknown, errors.New("unexpected access level")
	}

}

// Room is the room model
type Room struct {
	ID        uuid.UUID
	RoomName  string
	CreatedAt time.Time
	UpdatedAt time.Time

	RoomRestrictions []RoomRestriction
	Reservations     []Reservation
}

// Reservation is the reservation model
type Reservation struct {
	ID        uuid.UUID
	FirstName string
	LastName  string
	Email     string
	Phone     string
	StartDate time.Time
	EndDate   time.Time
	Processed bool
	RoomID    uuid.UUID
	CreatedAt time.Time
	UpdatedAt time.Time

	Room Room

	RoomRestrictions []RoomRestriction
}

// RoomRestriction is the room restriction model
type RoomRestriction struct {
	ID            uuid.UUID
	StartDate     time.Time
	EndDate       time.Time
	RoomID        uuid.UUID
	ReservationID uuid.UUID
	CreatedAt     time.Time
	UpdatedAt     time.Time

	Room        Room
	Reservation Reservation
}

// Type returns room restriction type
func (rr *RoomRestriction) Type() enums.RestrictionType {
	if !rr.ReservationID.IsNil() {
		return enums.ReservationRestriction
	}
	return enums.OwnerBlockRestriction
}

// MailData holds an email message
type MailData struct {
	To      string
	From    string
	Subject string
	Content string
}
