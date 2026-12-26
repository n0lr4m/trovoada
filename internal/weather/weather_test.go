package weather

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestFetch(t *testing.T) {
	tests := []struct {
		name    string
		status  int
		body    string
		delay   time.Duration
		want    Report
		wantErr bool
	}{
		{"ok", 200, `{"current":{"temperature_2m":21.4},"daily":{"temperature_2m_max":[26],"temperature_2m_min":[17.2]}}`, 0, Report{21.4, 26, 17.2}, false},
		{"zero current is valid", 200, `{"current":{"temperature_2m":0},"daily":{"temperature_2m_max":[3],"temperature_2m_min":[-4]}}`, 0, Report{0, 3, -4}, false},
		{"non-200", 500, `{}`, 0, Report{}, true},
		{"malformed", 200, `not json`, 0, Report{}, true},
		{"missing daily", 200, `{"current":{"temperature_2m":1}}`, 0, Report{}, true},
		{"timeout", 200, `{}`, 200 * time.Millisecond, Report{}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				time.Sleep(tt.delay)
				w.WriteHeader(tt.status)
				_, _ = w.Write([]byte(tt.body))
			}))
			defer srv.Close()
			ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
			defer cancel()
			got, err := Client{HTTP: srv.Client(), BaseURL: srv.URL}.Fetch(ctx, 1, 2)
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}
