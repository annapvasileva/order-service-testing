package calculatingcore

import (
	"context"
	"uuid"
)

type ICalculatingCore interface {
	CalculatePrice(id uuid.UUID, location Coordinates, items []Item, ctx context.Context) (Tugric, error)
}
