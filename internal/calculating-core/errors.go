package calculatingcore

import "errors"

var (
	ErrGeoService = errors.New("geo service error")
	ErrGeoTimeout = errors.New("geo service timeout")
)
