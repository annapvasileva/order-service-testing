package calculatingcore

type IGeoService interface {
	GetZoneFromCoords(latitude float64, longitude float64) Zone
}
