package geoservice

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"time"

	core "github.com/annapvasileva/order-service-testing/internal/calculating-core"
)

type Client struct {
	baseURL string
	timeout time.Duration
}

var _ core.IGeoService = (*Client)(nil)

type zoneRequest struct {
	Lat float64 `json:"lat"`
	Lon float64 `json:"lon"`
}

type zoneResponse struct {
	Zone string `json:"zone"`
}

func isTimeout(err error) bool {
	if errors.Is(err, context.DeadlineExceeded) {
		return true
	}

	var netErr net.Error
	return errors.As(err, &netErr) && netErr.Timeout()
}

func NewClient(baseURL string, timeout time.Duration) *Client {
	return &Client{baseURL: baseURL, timeout: timeout}
}

func (c *Client) GetZoneFromCoords(latitude float64, longitude float64, ctx context.Context) (core.Zone, error) {
	body, err := json.Marshal(zoneRequest{Lat: latitude, Lon: longitude})
	if err != nil {
		return "", err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/zone", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")

	httpClient := http.Client{Timeout: c.timeout}
	resp, err := httpClient.Do(req)
	if err != nil {
		if isTimeout(err) {
			return "", fmt.Errorf("%w: %v", core.ErrGeoTimeout, err)
		}
		return "", fmt.Errorf("%w: %v", core.ErrGeoService, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("%w: unexpected status %d", core.ErrGeoService, resp.StatusCode)
	}

	var result zoneResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("%w: decode response: %v", core.ErrGeoService, err)
	}

	zone := core.Zone(result.Zone)
	switch zone {
	case core.LOCAL, core.REGIONAL, core.REMOTE:
		return zone, nil
	default:
		return "", fmt.Errorf("%w: unknown zone %q", core.ErrGeoService, result.Zone)
	}
}
