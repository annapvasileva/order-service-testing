package system_test

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/annapvasileva/order-service-testing/internal/adapters"
	core "github.com/annapvasileva/order-service-testing/internal/calculating-core"
	"github.com/annapvasileva/order-service-testing/internal/geoservice"
)

const orderID = "11111111-1111-4111-8111-111111111111"

type orderItem struct {
	ID         string `json:"id"`
	Weight     int    `json:"weight"`
	Price      int    `json:"price"`
	PickupOnly bool   `json:"pickup_only"`
}

type quoteResponse struct {
	ID   string `json:"id"`
	Cost *int   `json:"cost"`
}

func TestDeliveryQuote_LocalFreeDelivery(t *testing.T) {
	server := newDeliveryServer(t, "LOCAL")
	items := []orderItem{
		{ID: "22222222-2222-4222-8222-222222222222", Weight: 1000, Price: 3000},
		{ID: "33333333-3333-4333-8333-333333333333", Weight: 2000, Price: 2000},
	}

	status, body := requestQuote(t, server, items)
	quote := requireSuccessfulQuote(t, status, body)
	if *quote.Cost != 0 {
		t.Errorf("delivery cost = %d, want 0 for LOCAL order worth 5000", *quote.Cost)
	}
}

func TestDeliveryQuote_WeightSurcharge(t *testing.T) {
	server := newDeliveryServer(t, "LOCAL")
	items := []orderItem{
		{ID: "22222222-2222-4222-8222-222222222222", Weight: 5000, Price: 100},
	}

	status, body := requestQuote(t, server, items)
	base := requireSuccessfulQuote(t, status, body)
	if *base.Cost <= 0 {
		t.Fatalf("delivery cost = %d, want a positive cost below the free delivery threshold", *base.Cost)
	}

	items[0].Weight = 5001
	status, body = requestQuote(t, server, items)
	withSurcharge := requireSuccessfulQuote(t, status, body)
	if got := *withSurcharge.Cost - *base.Cost; got != 50 {
		t.Errorf("cost increase from 5000 g to 5001 g = %d, want 50", got)
	}
}

func TestDeliveryQuote_Overweight(t *testing.T) {
	server := newDeliveryServer(t, "LOCAL")
	items := []orderItem{
		{ID: "22222222-2222-4222-8222-222222222222", Weight: 16000, Price: 100},
		{ID: "33333333-3333-4333-8333-333333333333", Weight: 16000, Price: 100},
	}

	status, body := requestQuote(t, server, items)
	requireRejectedQuote(t, status, body, "OVERWEIGHT", "shipment weight exceeds 30 kg")
}

func TestDeliveryQuote_PickupOnly(t *testing.T) {
	server := newDeliveryServer(t, "LOCAL")
	items := []orderItem{
		{ID: "22222222-2222-4222-8222-222222222222", Weight: 1000, Price: 100},
		{ID: "33333333-3333-4333-8333-333333333333", Weight: 2000, Price: 100, PickupOnly: true},
	}

	status, body := requestQuote(t, server, items)
	requireRejectedQuote(t, status, body, "PICKUP_ONLY", "order contains pickup-only item")
}

func newDeliveryServer(t *testing.T, zone string) *httptest.Server {
	t.Helper()

	geoMux := http.NewServeMux()
	geoMux.HandleFunc("POST /zone", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(map[string]string{"zone": zone}); err != nil {
			t.Errorf("write GeoService response: %v", err)
		}
	})
	geoServer := httptest.NewServer(geoMux)
	t.Cleanup(geoServer.Close)

	geoAdapter := geoservice.NewClient(geoServer.URL, 2*time.Second)
	calculator := core.NewCalculatingCore(geoAdapter)
	adapter := adapters.NewHttpAdapter(calculator)
	mux := http.NewServeMux()
	mux.HandleFunc("POST /delivery/quote", adapter.CalculateCost)
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	return server
}

func requestQuote(t *testing.T, server *httptest.Server, items []orderItem) (int, []byte) {
	t.Helper()
	request := struct {
		ID       string `json:"id"`
		Location struct {
			Lat float64 `json:"lat"`
			Lon float64 `json:"lon"`
		} `json:"location"`
		Items []orderItem `json:"items"`
	}{ID: orderID, Items: items}
	request.Location.Lat = 59.93
	request.Location.Lon = 30.31
	payload, err := json.Marshal(request)
	if err != nil {
		t.Fatalf("encode quote request: %v", err)
	}
	client := server.Client()
	client.Timeout = 3 * time.Second
	response, err := client.Post(server.URL+"/delivery/quote", "application/json", bytes.NewReader(payload))
	if err != nil {
		t.Fatalf("send quote request: %v", err)
	}
	defer response.Body.Close()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatalf("read quote response: %v", err)
	}
	return response.StatusCode, body
}

func requireSuccessfulQuote(t *testing.T, status int, body []byte) quoteResponse {
	t.Helper()
	if status != http.StatusOK {
		t.Fatalf("HTTP status = %d, want 200; body: %s", status, body)
	}
	var quote quoteResponse
	if err := json.Unmarshal(body, &quote); err != nil {
		t.Fatalf("decode quote response: %v; body: %s", err, body)
	}
	if quote.ID != orderID {
		t.Errorf("response id = %q, want %q", quote.ID, orderID)
	}
	if quote.Cost == nil {
		t.Fatalf("response must contain a non-null cost; body: %s", body)
	}
	return quote
}

func requireRejectedQuote(t *testing.T, status int, body []byte, wantCode, wantMessage string) {
	t.Helper()
	if status != http.StatusUnprocessableEntity {
		t.Fatalf("HTTP status = %d, want 422; body: %s", status, body)
	}
	var refusal struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	}
	if err := json.Unmarshal(body, &refusal); err != nil {
		t.Fatalf("decode refusal response: %v; body: %s", err, body)
	}
	if refusal.Code != wantCode {
		t.Errorf("refusal code = %q, want %q", refusal.Code, wantCode)
	}
	if refusal.Message != wantMessage {
		t.Errorf("refusal message = %q, want %q", refusal.Message, wantMessage)
	}
}
