package geoservice

import (
	"bytes"
	"context"
	"encoding/json"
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
		return "", err
	}
	defer resp.Body.Close()

	var result zoneResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", err
	}

	return core.Zone(result.Zone), nil
}
