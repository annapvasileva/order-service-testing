package calculatingcore

import "uuid"

type Item struct {
	Id         uuid.UUID
	Weight     int // в граммах
	Price      int // допускаем, что он целый, тут без разницы
	PickupOnly bool
}

type Zone string

const (
	LOCAL      Zone = "LOCAL"
	REGIONAL   Zone = "REGIONAL"
	REMOTE     Zone = "REMOTE"
	UNAVAIABLE Zone = "UNAVAILABLE"
)

type Price int
