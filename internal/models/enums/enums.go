// Package enums contains enumerated types for models
package enums

type RestrictionType string

const (
	ReservationRestriction RestrictionType = "reservation"
	OwnerBlockRestriction  RestrictionType = "owner_block"
)

func (rt RestrictionType) String() string {
	return string(rt)
}

type AccessLevel int

const (
	_     AccessLevel = iota // skip 0
	Admin                    // 1
	Stuff                    // 2
	User                     // 3
)

func (al AccessLevel) String() string {
	return [...]string{"Admin", "Stuff", "User"}[al]
}
