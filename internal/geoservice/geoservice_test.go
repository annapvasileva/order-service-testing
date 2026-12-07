package geoservice_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"sync/atomic"
	"testing"
	"time"

	core "github.com/annapvasileva/order-service-testing/internal/calculating-core"
	"github.com/annapvasileva/order-service-testing/internal/geoservice"
)

func readFixture(t *testing.T, name string) []byte {
	t.Helper()

	data, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatalf("read fixture %s: %v", name, err)
	}
	return data
}

func TestGetZoneFromCoords_SendsContractRequestAndReturnsZone(t *testing.T) {
	wantRequest := readFixture(t, "request.json")
	response := readFixture(t, "response_local.json")

	var requests atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)

		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want %s", r.Method, http.MethodPost)
		}
		if r.URL.Path != "/zone" {
			t.Errorf("path = %s, want /zone", r.URL.Path)
		}
		if got := r.Header.Get("Content-Type"); got != "application/json" {
			t.Errorf("Content-Type = %q, want %q", got, "application/json")
		}

		var gotBody, wantBody map[string]any
		if err := json.NewDecoder(r.Body).Decode(&gotBody); err != nil {
			t.Errorf("decode request body: %v", err)
		}
		if err := json.Unmarshal(wantRequest, &wantBody); err != nil {
			t.Errorf("decode request fixture: %v", err)
		}
		if !reflect.DeepEqual(gotBody, wantBody) {
			t.Errorf("request body = %v, want %v", gotBody, wantBody)
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(response)
	}))
	defer srv.Close()

	client := geoservice.NewClient(srv.URL, time.Second)

	got, err := client.GetZoneFromCoords(55.75, 37.61, context.Background())
	if err != nil {
		t.Fatalf("GetZoneFromCoords returned error: %v", err)
	}
	if got != core.LOCAL {
		t.Errorf("zone = %q, want %q", got, core.LOCAL)
	}
	if n := requests.Load(); n != 1 {
		t.Errorf("GeoService got %d requests, want 1", n)
	}
}

func TestGetZoneFromCoords_ReturnsErrGeoServiceOnContractViolation(t *testing.T) {
	tests := []struct {
		name   string
		status int
		body   []byte
	}{
		{
			name:   "bad coordinates rejected by GeoService",
			status: http.StatusBadRequest,
			body:   readFixture(t, "error_bad_coords.json"),
		},
		{
			name:   "internal error",
			status: http.StatusInternalServerError,
			body:   []byte(`{"error": "internal error"}`),
		},
		{
			name:   "unknown zone",
			status: http.StatusOK,
			body:   readFixture(t, "response_unknown_zone.json"),
		},
		{
			name:   "missing zone field",
			status: http.StatusOK,
			body:   []byte(`{}`),
		},
		{
			name:   "malformed json",
			status: http.StatusOK,
			body:   []byte(`{"zone":`),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tt.status)
				_, _ = w.Write(tt.body)
			}))
			defer srv.Close()

			client := geoservice.NewClient(srv.URL, time.Second)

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
			response := readFixture(t, tt.fixture)
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write(response)
			}))
			defer srv.Close()

			client := geoservice.NewClient(srv.URL, time.Second)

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
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
		case <-time.After(200 * time.Millisecond):
		}
	}))
	defer srv.Close()

	client := geoservice.NewClient(srv.URL, 50*time.Millisecond)

	got, err := client.GetZoneFromCoords(55.75, 37.61, context.Background())
	if !errors.Is(err, core.ErrGeoTimeout) {
		t.Errorf("error = %v, want %v", err, core.ErrGeoTimeout)
	}
	if got != "" {
		t.Errorf("zone = %q, want empty zone", got)
	}
}