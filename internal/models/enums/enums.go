// Package enums contains enumerated types for models
package enums

type RestrictionType string

const (
	ReservationRestriction RestrictionType = "reservation"
	OwnerBlockRestriction  RestrictionType = "owner_block"
)

type AccessLevel int

const (
	_     AccessLevel = iota // skip 0
	Admin                    // 1
	Stuff                    // 2
	User                     // 3
)
