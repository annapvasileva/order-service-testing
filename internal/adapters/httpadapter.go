package adapters

import (
	"encoding/json"
	"net/http"
	"uuid"

	core "github.com/annapvasileva/order-service-testing/internal/calculating-core"
)

type HttpAdapter struct {
	calculator core.ICalculatingCore
}

func NewHttpAdapter(core core.ICalculatingCore) HttpAdapter {
	return HttpAdapter{
		calculator: core,
	}
}

type calculateCostRequest struct {
	ID       uuid.UUID `json:"id"`
	Location struct {
		Lat float64 `json:"lat"`
		Lon float64 `json:"lon"`
	} `json:"location"`
	Items []struct {
		ID         uuid.UUID `json:"id"`
		Weight     int       `json:"weight"`
		Price      int       `json:"price"`
		PickupOnly bool      `json:"pickup_only"`
	} `json:"items"`
}

type costResponse struct {
	ID     uuid.UUID   `json:"id"`
	Zone   core.Zone   `json:"zone"`
	Weight core.Gramm  `json:"weight"`
	Cost   core.Tugric `json:"cost"`
}

func (h *HttpAdapter) CalculateCost(w http.ResponseWriter, r *http.Request) {
	var req calculateCostRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid args", http.StatusBadRequest)
		return
	}

	id := req.ID
	location := core.Coordinates{
		Latitude:  req.Location.Lat,
		Longitude: req.Location.Lon,
	}

	items := make([]core.Item, len(req.Items))
	for i, item := range req.Items {
		items[i] = core.Item{
			Id:         item.ID,
			Price:      core.Tugric(item.Price),
			Weight:     core.Gramm(item.Weight),
			PickupOnly: item.PickupOnly,
		}
	}

	resultPrice, err := h.calculator.CalculatePrice(id, location, items, r.Context())
	if err != nil {
		// Пока без конкретных ошибок кора
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(costResponse{id, resultPrice.Zone, resultPrice.Weight, resultPrice.Cost})
	w.WriteHeader(http.StatusAccepted)
}
