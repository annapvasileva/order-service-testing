package calculatingcore

import (
	"context"
	"math"
	"uuid"
)

type CalculatingCore struct {
	geoAdapter IGeoService
}

func (c CalculatingCore) CalculatePrice(_ uuid.UUID, location Coordinates, items []Item, ctx context.Context) (Quote, error) {
	for _, item := range items {
		if item.Weight <= 0 || item.Price < 0 {
			return Quote{}, ErrInvalidRequest
		}
	}
	if hasPickupOnly(items) {
		return Quote{}, ErrPickupOnly
	}
	weight := totalWeight(items)
	if weight == 0 {
		return Quote{}, ErrInvalidRequest
	}
	if isOverflow(weight) {
		return Quote{}, ErrOverweight
	}

	zone, err := c.geoAdapter.GetZoneFromCoords(location.Latitude, location.Longitude, ctx)
	if err != nil {
		return Quote{}, err
	}
	var baseCost, freeFrom Tugric
	switch zone {
	case LOCAL:
		baseCost, freeFrom = 300, 5000
	case REGIONAL:
		baseCost, freeFrom = 500, 8000
	case REMOTE:
		baseCost = 800
	default:
		return Quote{}, ErrGeoService
	}

	cost := baseCost + weightSurcharge(weight)
	if freeFrom > 0 && orderValueAtLeast(items, freeFrom) {
		cost = 0
	}
	return Quote{Zone: zone, Weight: weight, Cost: cost}, nil
}

func NewCalculatingCore(geoAdapter IGeoService) ICalculatingCore {
	return CalculatingCore{
		geoAdapter: geoAdapter,
	}
}

func orderValueAtLeast(items []Item, remaining Tugric) bool {
	for _, item := range items {
		if item.Price >= remaining {
			return true
		}
		remaining -= item.Price
	}
	return false
}

func totalWeight(items []Item) Gramm {
	var weight Gramm
	for _, item := range items {
		if item.Weight > math.MaxInt-weight {
			return math.MaxInt
		}
		weight += item.Weight
	}
	return weight
}

func weightSurcharge(weight Gramm) Tugric {
	const includedWeight Gramm = 5000
	if weight <= includedWeight {
		return 0
	}
	extraKilograms := (weight - includedWeight + 999) / 1000
	return Tugric(extraKilograms) * 50
}

func isOverflow(weight Gramm) bool {
	return weight > 30_000
}

func hasPickupOnly(items []Item) bool {
	for _, item := range items {
		if item.PickupOnly {
			return true
		}
	}
	return false
}
