package main

import (
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/annapvasileva/order-service-testing/internal/adapters"
	core "github.com/annapvasileva/order-service-testing/internal/calculating-core"
	"github.com/annapvasileva/order-service-testing/internal/geoservice"
)

func main() {
	geoURL := os.Getenv("GEOSERVICE_URL")
	if geoURL == "" {
		log.Fatal("Set GEOSERVICE_URL to the GeoService base URL, e.g. http://localhost:8081")
	}
	geoClient := geoservice.NewClient(strings.TrimRight(geoURL, "/"), 5*time.Second)
	calculator := core.NewCalculatingCore(geoClient)
	handler := adapters.NewHttpAdapter(calculator)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /delivery/quote", handler.CalculateCost)

	listenAddr := os.Getenv("HTTP_ADDR")
	if listenAddr == "" {
		listenAddr = ":8080"
	}
	log.Printf("Start serving on %s", listenAddr)
	log.Fatal(http.ListenAndServe(listenAddr, mux))
}
