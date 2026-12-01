package calculatingcore

import "context"

type IGeoService interface {
	GetZoneFromCoords(latitude float64, longitude float64, ctx context.Context) (Zone, error)
}
