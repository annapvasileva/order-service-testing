package calculatingcore

import (
	"context"
	"errors"
	"uuid"
)

type CalculatingCore struct {
	geoAdapter IGeoService
}

func (c CalculatingCore) CalculatePrice(id uuid.UUID, location Coordinates, items []Item, ctx context.Context) (Tugric, error) {
	return 0, errors.New("Not implemented")
}

func NewCalculatingCore(geoAdapter IGeoService) ICalculatingCore {
	return CalculatingCore{
		geoAdapter: geoAdapter,
	}
}

// По идее приватные функции не должны возвращать error, типа они noexcept
func totalWeight(items []Item) Gramm {
	// Not implemented
	return Gramm(0)
}

func weightSurcharge(weight Gramm) Tugric {
	// Not implemented
	return Tugric(0)
}

func isOverflow(weight Gramm) bool {
	// Not implemented
	return false
}

func hasPickupOnly(items []Item) bool {
	// Not implemeted
	return false
}
