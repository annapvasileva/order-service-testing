package adapters

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"uuid"

	core "github.com/annapvasileva/order-service-testing/internal/calculating-core"
)

type MockCalculator struct {
	quote core.Quote
	err   error

	called   bool
	gotID    uuid.UUID
	gotLoc   core.Coordinates
	gotItems []core.Item
}

func (m *MockCalculator) CalculatePrice(id uuid.UUID, location core.Coordinates, items []core.Item, ctx context.Context) (core.Quote, error) {
	m.called = true
	m.gotID = id
	m.gotLoc = location
	m.gotItems = items
	if m.err != nil {
		return core.Quote{}, m.err
	}
	return m.quote, nil
}

const validQuoteBody = `{
	"id": "550e8400-e29b-41d4-a716-446655440000",
	"location": { "lat": 55.75, "lon": 37.61 },
	"items": [
		{ "id": "6ba7b810-9dad-11d1-80b4-00c04fd430c8", "weight": 3000, "price": 200, "pickup_only": false }
	]
}`

func doRequest(t *testing.T, h HttpAdapter, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/delivery/quote", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.CalculateCost(rec, req)
	return rec
}

func decodeMap(t *testing.T, rec *httptest.ResponseRecorder) map[string]json.RawMessage {
	t.Helper()
	var m map[string]json.RawMessage
	if err := json.Unmarshal(rec.Body.Bytes(), &m); err != nil {
		t.Fatalf("response body is not a JSON object: %v (body=%q)", err, rec.Body.String())
	}
	return m
}

func decodeString(t *testing.T, raw json.RawMessage) string {
	t.Helper()
	var s string
	if err := json.Unmarshal(raw, &s); err != nil {
		t.Fatalf("field is not a JSON string: %v (raw=%s)", err, raw)
	}
	return s
}

func decodeInt(t *testing.T, raw json.RawMessage) int {
	t.Helper()
	var n int
	if err := json.Unmarshal(raw, &n); err != nil {
		t.Fatalf("field is not a JSON number: %v (raw=%s)", err, raw)
	}
	return n
}

func assertRefusal(t *testing.T, rec *httptest.ResponseRecorder, wantCode, wantMessage string) {
	t.Helper()
	m := decodeMap(t, rec)
	if len(m) != 2 {
		t.Fatalf("refusal body must be exactly {code,message}, got keys %v (body=%q)", m, rec.Body.String())
	}
	if got := decodeString(t, m["code"]); got != wantCode {
		t.Errorf("code = %q, want %q", got, wantCode)
	}
	if got := decodeString(t, m["message"]); got != wantMessage {
		t.Errorf("message = %q, want %q", got, wantMessage)
	}
}

func assertQuote(t *testing.T, rec *httptest.ResponseRecorder, wantID string, q core.Quote) {
	t.Helper()
	m := decodeMap(t, rec)
	if len(m) != 4 {
		t.Fatalf("success body must be exactly {id,zone,weight,cost}, got keys %v (body=%q)", m, rec.Body.String())
	}
	if got := decodeString(t, m["id"]); got != wantID {
		t.Errorf("id = %q, want %q", got, wantID)
	}
	if got := decodeString(t, m["zone"]); got != string(q.Zone) {
		t.Errorf("zone = %q, want %q (uppercase per contract)", got, string(q.Zone))
	}
	if got := decodeInt(t, m["weight"]); got != int(q.Weight) {
		t.Errorf("weight = %d, want %d (adapter must not alter core values)", got, int(q.Weight))
	}
	if got := decodeInt(t, m["cost"]); got != int(q.Cost) {
		t.Errorf("cost = %d, want %d (adapter must not alter core values)", got, int(q.Cost))
	}
}

func TestCalculateCost_BrokenJSON(t *testing.T) {
	mock := &MockCalculator{}
	h := NewHttpAdapter(mock)

	rec := doRequest(t, h, `{"broken json"`)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
	assertRefusal(t, rec, "INVALID_REQUEST", "invalid request payload")
	if mock.called {
		t.Errorf("core must NOT be called when JSON is broken (validation before core)")
	}
}

func TestCalculateCost_CoreErrorMapping(t *testing.T) {
	tests := []struct {
		name        string
		coreErr     error
		wantStatus  int
		wantCode    string
		wantMessage string
	}{
		{name: "invalid_request", coreErr: core.ErrInvalidRequest, wantStatus: http.StatusBadRequest, wantCode: "INVALID_REQUEST", wantMessage: "invalid request data"},
		{name: "pickup_only", coreErr: core.ErrPickupOnly, wantStatus: http.StatusUnprocessableEntity, wantCode: "PICKUP_ONLY", wantMessage: "order contains pickup-only item"},
		{name: "overweight", coreErr: core.ErrOverweight, wantStatus: http.StatusUnprocessableEntity, wantCode: "OVERWEIGHT", wantMessage: "shipment weight exceeds 30 kg"},
		{name: "geo_service_error", coreErr: core.ErrGeoService, wantStatus: http.StatusBadGateway, wantCode: "GEO_SERVICE_ERROR", wantMessage: "geo service error"},
		{name: "geo_service_timeout", coreErr: core.ErrGeoTimeout, wantStatus: http.StatusGatewayTimeout, wantCode: "GEO_SERVICE_TIMEOUT", wantMessage: "geo service timeout"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mock := &MockCalculator{err: tt.coreErr}
			h := NewHttpAdapter(mock)

			rec := doRequest(t, h, validQuoteBody)

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			assertRefusal(t, rec, tt.wantCode, tt.wantMessage)
			if !mock.called {
				t.Errorf("core was not called; adapter must delegate to core for non-transport errors")
			}
		})
	}
}

func TestCalculateCost_Success(t *testing.T) {
	tests := []struct {
		name  string
		quote core.Quote
	}{
		{name: "local_paid", quote: core.Quote{Zone: core.LOCAL, Weight: 3000, Cost: 300}},
		{name: "local_free", quote: core.Quote{Zone: core.LOCAL, Weight: 5000, Cost: 0}},
		{name: "regional_paid", quote: core.Quote{Zone: core.REGIONAL, Weight: 6001, Cost: 600}},
		{name: "regional_free", quote: core.Quote{Zone: core.REGIONAL, Weight: 5000, Cost: 0}},
		{name: "remote_always_paid", quote: core.Quote{Zone: core.REMOTE, Weight: 3000, Cost: 800}},
	}

	const wantID = "550e8400-e29b-41d4-a716-446655440000"

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mock := &MockCalculator{quote: tt.quote}
			h := NewHttpAdapter(mock)

			rec := doRequest(t, h, validQuoteBody)

			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
			}
			assertQuote(t, rec, wantID, tt.quote)
			if !mock.called {
				t.Errorf("core was not called on success path")
			}
		})
	}
}

func TestCalculateCost_MapsInputToCore(t *testing.T) {
	const (
		wantID     = "550e8400-e29b-41d4-a716-446655440000"
		wantItemID = "6ba7b810-9dad-11d1-80b4-00c04fd430c8"
	)
	body := `{
		"id": "` + wantID + `",
		"location": { "lat": 55.75, "lon": 37.61 },
		"items": [
			{ "id": "` + wantItemID + `", "weight": 3000, "price": 200, "pickup_only": true }
		]
	}`

	mock := &MockCalculator{}
	h := NewHttpAdapter(mock)

	_ = doRequest(t, h, body)

	if !mock.called {
		t.Fatalf("core was not called; cannot verify input mapping on a stub")
	}
	if got := mock.gotID.String(); got != wantID {
		t.Errorf("core got id = %q, want %q", got, wantID)
	}
	if mock.gotLoc.Latitude != 55.75 || mock.gotLoc.Longitude != 37.61 {
		t.Errorf("core got location = %+v, want {Latitude:55.75 Longitude:37.61}", mock.gotLoc)
	}
	if len(mock.gotItems) != 1 {
		t.Fatalf("core got %d items, want 1", len(mock.gotItems))
	}
	it := mock.gotItems[0]
	if got := it.Id.String(); got != wantItemID {
		t.Errorf("core got item.id = %q, want %q", got, wantItemID)
	}
	if int(it.Weight) != 3000 {
		t.Errorf("core got item.weight = %d (Gramm), want 3000", int(it.Weight))
	}
	if int(it.Price) != 200 {
		t.Errorf("core got item.price = %d (Tugric), want 200", int(it.Price))
	}
	if !it.PickupOnly {
		t.Errorf("core got item.pickup_only = false, want true")
	}
}
