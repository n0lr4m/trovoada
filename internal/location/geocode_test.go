package location

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

const multi = `{"results":[
 {"name":"São Tomé","admin1":"Santo Antônio","country":"São Tomé and Príncipe","latitude":0.3,"longitude":6.7},
 {"name":"São Tomé","admin1":"Paraná","country":"Brazil","latitude":-23.5,"longitude":-52.6}]}`

func TestGeocode(t *testing.T) {
	tests := []struct {
		name    string
		query   string
		status  int
		body    string
		want    Location
		wantErr bool
	}{
		{"top result", "São Tomé", 200, multi, Location{City: "São Tomé", Region: "Santo Antônio", Country: "São Tomé and Príncipe", Lat: 0.3, Lon: 6.7}, false},
		{"state picks match", "São Tomé, Paraná", 200, multi, Location{City: "São Tomé", Region: "Paraná", Country: "Brazil", Lat: -23.5, Lon: -52.6}, false},
		{"accent-insensitive", "São Tomé, parana", 200, multi, Location{City: "São Tomé", Region: "Paraná", Country: "Brazil", Lat: -23.5, Lon: -52.6}, false},
		{"country qualifier", "São Tomé, Brazil", 200, multi, Location{City: "São Tomé", Region: "Paraná", Country: "Brazil", Lat: -23.5, Lon: -52.6}, false},
		{"unmatched state errors", "São Tomé, Bahia", 200, multi, Location{}, true},
		{"not found", "Nowhere", 200, `{}`, Location{}, true},
		{"empty", "  ", 200, `{}`, Location{}, true},
		{"empty name with comma", ", Paraná", 200, `{}`, Location{}, true},
		{"non-200", "X", 500, `{}`, Location{}, true},
		{"malformed", "X", 200, `bad`, Location{}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tt.status)
				_, _ = w.Write([]byte(tt.body))
			}))
			defer srv.Close()
			got, err := Client{HTTP: srv.Client(), GeocodeURL: srv.URL}.Geocode(context.Background(), tt.query)
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestString(t *testing.T) {
	if got := (Location{City: "A", Country: "B"}).String(); got != "A, B" {
		t.Errorf("got %q", got)
	}
	if got := (Location{City: "A", Region: "R", Country: "B"}).String(); got != "A, R, B" {
		t.Errorf("got %q", got)
	}
}
