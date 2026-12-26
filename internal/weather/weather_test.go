package weather

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

const okBody = `{"current":{"temperature_2m":21.4},"daily":{
 "time":["2026-12-25","2026-12-26"],
 "weather_code":[95,0],
 "temperature_2m_max":[26,28.5],
 "temperature_2m_min":[17.2,18],
 "precipitation_probability_max":[80.4,null]}}`

func TestFetch(t *testing.T) {
	tests := []struct {
		name    string
		status  int
		body    string
		delay   time.Duration
		wantErr bool
	}{
		{"ok", 200, okBody, 0, false},
		{"non-200", 500, `{}`, 0, true},
		{"malformed", 200, `not json`, 0, true},
		{"missing daily", 200, `{"current":{"temperature_2m":1}}`, 0, true},
		{"missing current", 200, `{"daily":{"time":["2026-12-25"],"weather_code":[0],"temperature_2m_max":[1],"temperature_2m_min":[0],"precipitation_probability_max":[1]}}`, 0, true},
		{"mismatched lengths", 200, `{"current":{"temperature_2m":1},"daily":{"time":["2026-12-25","2026-12-26"],"weather_code":[0],"temperature_2m_max":[1],"temperature_2m_min":[0],"precipitation_probability_max":[1]}}`, 0, true},
		{"bad date", 200, `{"current":{"temperature_2m":1},"daily":{"time":["nope"],"weather_code":[0],"temperature_2m_max":[1],"temperature_2m_min":[0],"precipitation_probability_max":[1]}}`, 0, true},
		{"timeout", 200, okBody, 200 * time.Millisecond, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if tt.name == "ok" && r.URL.Query().Get("forecast_days") != "7" {
					t.Errorf("forecast_days = %q", r.URL.Query().Get("forecast_days"))
				}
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
			if tt.wantErr {
				return
			}
			if got.Current != 21.4 || len(got.Days) != 2 {
				t.Fatalf("got %+v", got)
			}
			d0, d1 := got.Days[0], got.Days[1]
			if d0.Max != 26 || d0.Min != 17.2 || d0.Code != 95 || d0.RainPct == nil || *d0.RainPct != 80 {
				t.Errorf("day0 = %+v", d0)
			}
			if d0.Date.Format("2006-01-02") != "2026-12-25" {
				t.Errorf("day0 date = %v", d0.Date)
			}
			if d1.RainPct != nil {
				t.Errorf("null rain should be nil, got %d", *d1.RainPct)
			}
		})
	}
}

func TestDescribe(t *testing.T) {
	for code, want := range map[int]string{
		0: "Clear", 2: "Partly cloudy", 3: "Overcast", 45: "Fog", 53: "Drizzle",
		63: "Rain", 73: "Snow", 81: "Showers", 95: "Thunderstorm", 999: "Unknown",
	} {
		if got := Describe(code); got != want {
			t.Errorf("Describe(%d) = %q, want %q", code, got, want)
		}
	}
}

func TestFormatWeek(t *testing.T) {
	p := 80
	r := Report{Days: []Day{
		{Date: time.Date(2026, 12, 25, 0, 0, 0, 0, time.UTC), Max: 26, Min: 17.2, Code: 95, RainPct: &p},
		{Date: time.Date(2026, 12, 26, 0, 0, 0, 0, time.UTC), Max: 28.5, Min: 18, Code: 0},
	}}
	want := "Today    17.2° /  26.0°  Thunderstorm    80%\n" +
		"Sat 26   18.0° /  28.5°  Clear             –"
	if got := FormatWeek(r); got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
	if !strings.Contains(FormatWeek(r), "\n") {
		t.Error("expected one row per day")
	}
}
