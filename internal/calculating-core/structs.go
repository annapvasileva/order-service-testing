package calculatingcore

import "uuid"

type Tugric int
type Gramm int

type Item struct {
	Id         uuid.UUID
	Weight     Gramm
	Price      Tugric
	PickupOnly bool
}

type Coordinates struct {
	Latitude  float64
	Longitude float64
}

type Zone string

type Quote struct {
	Zone   Zone
	Weight Gramm
	Cost   Tugric
}

const (
	LOCAL      Zone = "LOCAL"
	REGIONAL   Zone = "REGIONAL"
	REMOTE     Zone = "REMOTE"
	UNAVAIABLE Zone = "UNAVAILABLE"
)
