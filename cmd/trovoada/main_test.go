package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"trovoada/internal/location"
	"trovoada/internal/weather"
)

func TestLookup(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasPrefix(r.URL.Path, "/v1/search"):
			_, _ = w.Write([]byte(`{"results":[{"name":"Lisbon","country":"Portugal","latitude":38.7,"longitude":-9.1}]}`))
		case strings.HasPrefix(r.URL.Path, "/v1/forecast"):
			_, _ = w.Write([]byte(`{"current":{"temperature_2m":20},"daily":{"temperature_2m_max":[25],"temperature_2m_min":[15]}}`))
		default:
			_, _ = w.Write([]byte(`{"success":true,"city":"Curitiba","country":"Brazil","latitude":-25.4,"longitude":-49.2}`))
		}
	}))
	defer srv.Close()
	loc := location.Client{HTTP: srv.Client(), BaseURL: srv.URL, GeocodeURL: srv.URL}
	wx := weather.Client{HTTP: srv.Client(), BaseURL: srv.URL}

	got, r, err := lookup(context.Background(), "Lisbon", loc, wx)
	if err != nil || got != "Lisbon, Portugal" {
		t.Fatalf("city override: %q, %v", got, err)
	}
	if want := "Lisbon, Portugal  20.0°C  (max 25.0° / min 15.0°)"; format(got, r) != want {
		t.Errorf("format = %q, want %q", format(got, r), want)
	}
	if got, _, err = lookup(context.Background(), "", loc, wx); err != nil || got != "Curitiba, Brazil" {
		t.Errorf("auto-detect: %q, %v", got, err)
	}
}
