package location

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

const DefaultGeocodeURL = "https://geocoding-api.open-meteo.com"

type geoResult struct {
	Name    string  `json:"name"`
	Admin1  string  `json:"admin1"`
	Country string  `json:"country"`
	Lat     float64 `json:"latitude"`
	Lon     float64 `json:"longitude"`
}

// Geocode resolves "City" or "City, Region" (state/province or country) to a
// Location. Without a region it uses the top search result; with one it picks
// the first result whose region or country matches, and fails rather than
// returning a different place.
func (c Client) Geocode(ctx context.Context, query string) (Location, error) {
	name, qualifier, _ := strings.Cut(query, ",")
	name, qualifier = strings.TrimSpace(name), strings.TrimSpace(qualifier)
	if name == "" {
		return Location{}, fmt.Errorf("geocode: empty city name")
	}
	u := fmt.Sprintf("%s/v1/search?name=%s&count=20", c.GeocodeURL, url.QueryEscape(name))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return Location{}, fmt.Errorf("build geocode request: %w", err)
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return Location{}, fmt.Errorf("geocode %q: %w", query, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return Location{}, fmt.Errorf("geocode %q: unexpected status %s", query, resp.Status)
	}
	var r struct {
		Results []geoResult `json:"results"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&r); err != nil {
		return Location{}, fmt.Errorf("decode geocode: %w", err)
	}
	if len(r.Results) == 0 {
		return Location{}, fmt.Errorf("city %q not found", query)
	}
	for _, g := range r.Results {
		if qualifier == "" || fold(g.Admin1) == fold(qualifier) || fold(g.Country) == fold(qualifier) {
			return Location{City: g.Name, Region: g.Admin1, Country: g.Country, Lat: g.Lat, Lon: g.Lon}, nil
		}
	}
	return Location{}, fmt.Errorf("city %q not found (no %q match for region %q)", query, name, qualifier)
}

// fold lowercases and strips accents so "Paraná" matches "parana".
func fold(s string) string {
	var b strings.Builder
	for _, r := range norm.NFD.String(strings.ToLower(strings.TrimSpace(s))) {
		if !unicode.Is(unicode.Mn, r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}
