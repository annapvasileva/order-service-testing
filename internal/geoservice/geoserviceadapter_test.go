package geoservice_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	core "github.com/annapvasileva/order-service-testing/internal/calculating-core"
	"github.com/annapvasileva/order-service-testing/internal/geoservice"
	"github.com/annapvasileva/order-service-testing/internal/testutil/geostub"
)

func readFixture(t *testing.T, name string) []byte {
	t.Helper()

	data, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatalf("read fixture %s: %v", name, err)
	}
	return data
}

func decodeJSON(t *testing.T, data []byte) map[string]any {
	t.Helper()

	var decoded map[string]any
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("decode json %q: %v", data, err)
	}
	return decoded
}

func TestGetZoneFromCoords_SendsContractRequestAndReturnsZone(t *testing.T) {
	stub := geostub.New(t, geostub.Response{
		Status: http.StatusOK,
		Body:   readFixture(t, "response_local.json"),
	})
	client := geoservice.NewClient(stub.URL, time.Second)

	got, err := client.GetZoneFromCoords(55.75, 37.61, context.Background())
	if err != nil {
		t.Fatalf("GetZoneFromCoords returned error: %v", err)
	}
	if got != core.LOCAL {
		t.Errorf("zone = %q, want %q", got, core.LOCAL)
	}

	requests := stub.Requests()
	if len(requests) != 1 {
		t.Fatalf("GeoService got %d requests, want 1", len(requests))
	}

	request := requests[0]
	if request.Method != http.MethodPost {
		t.Errorf("method = %s, want %s", request.Method, http.MethodPost)
	}
	if request.Path != "/zone" {
		t.Errorf("path = %s, want /zone", request.Path)
	}
	if got := request.Header.Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type = %q, want %q", got, "application/json")
	}

	gotBody := decodeJSON(t, request.Body)
	wantBody := decodeJSON(t, readFixture(t, "request.json"))
	if !reflect.DeepEqual(gotBody, wantBody) {
		t.Errorf("request body = %v, want %v", gotBody, wantBody)
	}
}

func TestGetZoneFromCoords_ReturnsErrGeoServiceOnContractViolation(t *testing.T) {
	tests := []struct {
		name     string
		response geostub.Response
	}{
		{
			name: "bad coordinates rejected by GeoService",
			response: geostub.Response{
				Status: http.StatusBadRequest,
				Body:   readFixture(t, "error_bad_coords.json"),
			},
		},
		{
			name: "internal error",
			response: geostub.Response{
				Status: http.StatusInternalServerError,
				Body:   []byte(`{"error": "internal error"}`),
			},
		},
		{
			name: "unknown zone",
			response: geostub.Response{
				Status: http.StatusOK,
				Body:   readFixture(t, "response_unknown_zone.json"),
			},
		},
		{
			name: "missing zone field",
			response: geostub.Response{
				Status: http.StatusOK,
				Body:   []byte(`{}`),
			},
		},
		{
			name: "malformed json",
			response: geostub.Response{
				Status: http.StatusOK,
				Body:   []byte(`{"zone":`),
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := geostub.New(t, tt.response)
			client := geoservice.NewClient(stub.URL, time.Second)

			got, err := client.GetZoneFromCoords(55.75, 37.61, context.Background())
			if !errors.Is(err, core.ErrGeoService) {
				t.Errorf("error = %v, want %v", err, core.ErrGeoService)
			}
			if got != "" {
				t.Errorf("zone = %q, want empty zone", got)
			}
		})
	}
}

func TestGetZoneFromCoords_ReturnsZoneFromResponse(t *testing.T) {
	tests := []struct {
		name    string
		fixture string
		want    core.Zone
	}{
		{name: "local", fixture: "response_local.json", want: core.LOCAL},
		{name: "regional", fixture: "response_regional.json", want: core.REGIONAL},
		{name: "remote", fixture: "response_remote.json", want: core.REMOTE},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := geostub.New(t, geostub.Response{
				Status: http.StatusOK,
				Body:   readFixture(t, tt.fixture),
			})
			client := geoservice.NewClient(stub.URL, time.Second)

			got, err := client.GetZoneFromCoords(55.75, 37.61, context.Background())
			if err != nil {
				t.Fatalf("GetZoneFromCoords returned error: %v", err)
			}
			if got != tt.want {
				t.Errorf("zone = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestGetZoneFromCoords_ReturnsErrGeoTimeoutWhenGeoServiceIsTooSlow(t *testing.T) {
	stub := geostub.New(t, geostub.Response{
		Status: http.StatusOK,
		Body:   readFixture(t, "response_local.json"),
		Delay:  200 * time.Millisecond,
	})
	client := geoservice.NewClient(stub.URL, 50*time.Millisecond)

	got, err := client.GetZoneFromCoords(55.75, 37.61, context.Background())
	if !errors.Is(err, core.ErrGeoTimeout) {
		t.Errorf("error = %v, want %v", err, core.ErrGeoTimeout)
	}
	if got != "" {
		t.Errorf("zone = %q, want empty zone", got)
	}
}
