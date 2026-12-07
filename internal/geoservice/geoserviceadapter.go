package geoservice

import (
	"context"
	"time"

	core "github.com/annapvasileva/order-service-testing/internal/calculating-core"
)

type Client struct {
	baseURL string
	timeout time.Duration
}

var _ core.IGeoService = (*Client)(nil)

func NewClient(baseURL string, timeout time.Duration) *Client {
	return &Client{baseURL: baseURL, timeout: timeout}
}

func (c *Client) GetZoneFromCoords(latitude float64, longitude float64, ctx context.Context) (core.Zone, error) {
	return "", nil
}
