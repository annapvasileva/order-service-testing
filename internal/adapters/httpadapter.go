package adapters

import (
	"encoding/json"
	"errors"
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

type errorResponse struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (h *HttpAdapter) CalculateCost(w http.ResponseWriter, r *http.Request) {
	var req calculateCostRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid request payload")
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

	quote, err := h.calculator.CalculatePrice(id, location, items, r.Context())
	if err != nil {
		status, code, message := mapCoreError(err)
		writeError(w, status, code, message)
		return
	}

	writeSuccess(w, costResponse{
		ID:     req.ID,
		Zone:   quote.Zone,
		Weight: quote.Weight,
		Cost:   quote.Cost,
	})
}

func mapCoreError(err error) (status int, code, message string) {
	switch {
	case errors.Is(err, core.ErrInvalidRequest):
		return http.StatusBadRequest, "INVALID_REQUEST", "invalid request data"
	case errors.Is(err, core.ErrPickupOnly):
		return http.StatusUnprocessableEntity, "PICKUP_ONLY", "order contains pickup-only item"
	case errors.Is(err, core.ErrOverweight):
		return http.StatusUnprocessableEntity, "OVERWEIGHT", "shipment weight exceeds 30 kg"
	case errors.Is(err, core.ErrGeoService):
		return http.StatusBadGateway, "GEO_SERVICE_ERROR", "geo service error"
	case errors.Is(err, core.ErrGeoTimeout):
		return http.StatusGatewayTimeout, "GEO_SERVICE_TIMEOUT", "geo service timeout"
	default:
		return http.StatusInternalServerError, "INTERNAL_ERROR", "internal error"
	}
}

func writeSuccess(w http.ResponseWriter, body costResponse) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(body)
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(errorResponse{Code: code, Message: message})
}
