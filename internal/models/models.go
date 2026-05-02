package models

import (
	"time"

	"github.com/gofrs/uuid/v5"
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

// Room is the room model
type Room struct {
	ID        uuid.UUID
	RoomName  string
	CreatedAt time.Time
	UpdatedAt time.Time

	RoomRestrictions []RoomRestriction
	Reservations     []Reservation
}

// Restriction is the restriction model
type Restriction struct {
	ID              uuid.UUID
	RestrictionName string
	CreatedAt       time.Time
	UpdatedAt       time.Time

	RoomRestrictions []RoomRestriction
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
	RestrictionID uuid.UUID
	CreatedAt     time.Time
	UpdatedAt     time.Time

	Room        Room
	Reservation Reservation
	Restriction Restriction
}

// MailData holds an email message
type MailData struct {
	To      string
	From    string
	Subject string
	Content string
}
