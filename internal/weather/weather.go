// Package weather fetches current conditions and a 7-day forecast from Open-Meteo.
package weather

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"
)

const DefaultBaseURL = "https://api.open-meteo.com"

// Day is one day's forecast in degrees Celsius.
type Day struct {
	Date    time.Time // calendar date at the forecast location
	Max     float64
	Min     float64
	Code    int  // WMO weather code
	RainPct *int // precipitation probability; nil when unknown
}

// Report holds the current temperature and the daily forecast. Days[0] is today.
type Report struct {
	Current float64
	Days    []Day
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
		Time []string   `json:"time"`
		Code []int      `json:"weather_code"`
		Max  []float64  `json:"temperature_2m_max"`
		Min  []float64  `json:"temperature_2m_min"`
		Rain []*float64 `json:"precipitation_probability_max"`
	} `json:"daily"`
}

// Fetch returns the current temperature and a 7-day forecast for a position.
func (c Client) Fetch(ctx context.Context, lat, lon float64) (Report, error) {
	url := fmt.Sprintf("%s/v1/forecast?latitude=%f&longitude=%f"+
		"&current=temperature_2m"+
		"&daily=weather_code,temperature_2m_max,temperature_2m_min,precipitation_probability_max"+
		"&timezone=auto&forecast_days=7", c.BaseURL, lat, lon)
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
	return r.toReport()
}

func (r response) toReport() (Report, error) {
	d := r.Daily
	n := len(d.Time)
	if r.Current.Temp == nil || n == 0 ||
		len(d.Code) != n || len(d.Max) != n || len(d.Min) != n || len(d.Rain) != n {
		return Report{}, errors.New("fetch weather: incomplete response")
	}
	days := make([]Day, n)
	for i := range days {
		date, err := time.Parse("2006-01-02", d.Time[i])
		if err != nil {
			return Report{}, fmt.Errorf("fetch weather: bad date %q: %w", d.Time[i], err)
		}
		days[i] = Day{Date: date, Max: d.Max[i], Min: d.Min[i], Code: d.Code[i]}
		if d.Rain[i] != nil {
			p := int(*d.Rain[i] + 0.5)
			days[i].RainPct = &p
		}
	}
	return Report{Current: *r.Current.Temp, Days: days}, nil
}
