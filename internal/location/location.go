// Package location detects the user's approximate location from their public IP.
package location

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

const DefaultBaseURL = "https://ipwho.is"

// Location is an approximate geographic position.
type Location struct {
	City    string
	Country string
	Region  string // state/province, when known
	Lat     float64
	Lon     float64
}

// Client resolves the caller's location.
type Client struct {
	HTTP       *http.Client
	BaseURL    string // IP geolocation service
	GeocodeURL string // city-name geocoding service
}

type response struct {
	Success bool    `json:"success"`
	Message string  `json:"message"`
	City    string  `json:"city"`
	Country string  `json:"country"`
	Lat     float64 `json:"latitude"`
	Lon     float64 `json:"longitude"`
}

// Detect returns the location associated with the caller's public IP.
func (c Client) Detect(ctx context.Context) (Location, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.BaseURL+"/", nil)
	if err != nil {
		return Location{}, fmt.Errorf("build location request: %w", err)
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return Location{}, fmt.Errorf("detect location: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return Location{}, fmt.Errorf("detect location: unexpected status %s", resp.Status)
	}
	var r response
	if err := json.NewDecoder(resp.Body).Decode(&r); err != nil {
		return Location{}, fmt.Errorf("decode location: %w", err)
	}
	if !r.Success {
		return Location{}, fmt.Errorf("detect location: %s", r.Message)
	}
	return Location{City: r.City, Country: r.Country, Lat: r.Lat, Lon: r.Lon}, nil
}

// String renders "City, Region, Country", omitting an unknown region.
func (l Location) String() string {
	if l.Region == "" {
		return l.City + ", " + l.Country
	}
	return l.City + ", " + l.Region + ", " + l.Country
}
