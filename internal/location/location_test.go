package location

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestDetect(t *testing.T) {
	tests := []struct {
		name    string
		status  int
		body    string
		want    Location
		wantErr bool
	}{
		{"ok", 200, `{"success":true,"city":"São Paulo","country":"Brazil","latitude":-23.5,"longitude":-46.6}`, Location{City: "São Paulo", Country: "Brazil", Lat: -23.5, Lon: -46.6}, false},
		{"api failure", 200, `{"success":false,"message":"rate limited"}`, Location{}, true},
		{"non-200", 503, `{}`, Location{}, true},
		{"malformed", 200, `nope`, Location{}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tt.status)
				_, _ = w.Write([]byte(tt.body))
			}))
			defer srv.Close()
			got, err := Client{HTTP: srv.Client(), BaseURL: srv.URL}.Detect(context.Background())
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}
