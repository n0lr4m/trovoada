// Package weather fetches current conditions from Open-Meteo.
package weather

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
)

const DefaultBaseURL = "https://api.open-meteo.com"

// Report holds temperatures in degrees Celsius.
type Report struct {
	Current float64
	Max     float64
	Min     float64
}

// Client fetches weather reports.
type Client struct {
	HTTP    *http.Client
	BaseURL string
}

type response struct {
	Current struct {
		Temp *float64 `json:"temperature_2m"`
	} `json:"current"`
	Daily struct {
		Max []float64 `json:"temperature_2m_max"`
		Min []float64 `json:"temperature_2m_min"`
	} `json:"daily"`
}

// Fetch returns the current temperature and today's max/min for a position.
func (c Client) Fetch(ctx context.Context, lat, lon float64) (Report, error) {
	url := fmt.Sprintf("%s/v1/forecast?latitude=%f&longitude=%f"+
		"&current=temperature_2m&daily=temperature_2m_max,temperature_2m_min"+
		"&timezone=auto&forecast_days=1", c.BaseURL, lat, lon)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return Report{}, fmt.Errorf("build weather request: %w", err)
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return Report{}, fmt.Errorf("fetch weather: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return Report{}, fmt.Errorf("fetch weather: unexpected status %s", resp.Status)
	}
	var r response
	if err := json.NewDecoder(resp.Body).Decode(&r); err != nil {
		return Report{}, fmt.Errorf("decode weather: %w", err)
	}
	if r.Current.Temp == nil || len(r.Daily.Max) == 0 || len(r.Daily.Min) == 0 {
		return Report{}, errors.New("fetch weather: incomplete response")
	}
	return Report{Current: *r.Current.Temp, Max: r.Daily.Max[0], Min: r.Daily.Min[0]}, nil
}
