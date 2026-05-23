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

//go:generate stringer -type=AccessLevel -trimprefix=AccessLevel
type AccessLevel int

const (
	_ AccessLevel = iota
	AccessLevelAdmin
	AccessLevelStuff
	AccessLevelUser
)
