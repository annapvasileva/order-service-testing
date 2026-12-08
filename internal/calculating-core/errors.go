package calculatingcore

import "errors"

var (
	ErrGeoService = errors.New("geo service error")
	ErrGeoTimeout = errors.New("geo service timeout")

	ErrInvalidRequest = errors.New("invalid request")
	ErrPickupOnly     = errors.New("order contains pickup-only item")
	ErrOverweight     = errors.New("shipment weight exceeds limit")
)
