package main

import (
	"context"
	"log"
	"net/http"

	"uuid"

	"github.com/annapvasileva/order-service-testing/internal/adapters"
	core "github.com/annapvasileva/order-service-testing/internal/calculating-core"
)

type MockCalculator struct {
}

func (m MockCalculator) CalculatePrice(id uuid.UUID, location core.Coordinates, items []core.Item, ctx context.Context) (core.Tugric, error) {
	return 67, nil
}

func main() {
	handler := adapters.NewHttpAdapter(MockCalculator{})

	mux := http.NewServeMux()
	mux.HandleFunc("POST /delivery/quote", handler.CalculateCost)

	log.Println("Start serving on :8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
