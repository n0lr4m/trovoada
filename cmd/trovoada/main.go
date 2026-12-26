// Command trovoada prints the current temperature and today's max/min for a
// city, or for the location detected from the caller's public IP.
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"trovoada/internal/location"
	"trovoada/internal/tui"
	"trovoada/internal/weather"
)

func main() {
	city := flag.String("city", "", "city name (default: auto-detect from IP)")
	interactive := flag.Bool("tui", false, "interactive full-screen view (r refresh, q quit)")
	flag.Parse()
	// Unquoted multi-word names ("--city São Tomé, Paraná") arrive as extra args.
	query := strings.TrimSpace(strings.Join(append([]string{*city}, flag.Args()...), " "))

	httpClient := &http.Client{Timeout: 10 * time.Second}
	loc := location.Client{HTTP: httpClient, BaseURL: location.DefaultBaseURL, GeocodeURL: location.DefaultGeocodeURL}
	wx := weather.Client{HTTP: httpClient, BaseURL: weather.DefaultBaseURL}

	if err := run(query, *interactive, os.Stdout, loc, wx); err != nil {
		fmt.Fprintln(os.Stderr, "trovoada:", err)
		os.Exit(1)
	}
}

func run(city string, interactive bool, out io.Writer, loc location.Client, wx weather.Client) error {
	fetch := func(ctx context.Context) (string, weather.Report, error) {
		return lookup(ctx, city, loc, wx)
	}
	if interactive {
		_, err := tea.NewProgram(tui.New(fetch), tea.WithAltScreen()).Run()
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	place, r, err := fetch(ctx)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(out, format(place, r))
	return err
}

func lookup(ctx context.Context, city string, loc location.Client, wx weather.Client) (string, weather.Report, error) {
	var (
		l   location.Location
		err error
	)
	if city != "" {
		l, err = loc.Geocode(ctx, city)
	} else {
		l, err = loc.Detect(ctx)
	}
	if err != nil {
		return "", weather.Report{}, err
	}
	r, err := wx.Fetch(ctx, l.Lat, l.Lon)
	if err != nil {
		return "", weather.Report{}, err
	}
	return l.String(), r, nil
}

func format(place string, r weather.Report) string {
	today := r.Days[0]
	return fmt.Sprintf("%s  %.1f°C  (max %.1f° / min %.1f°)\n\n%s",
		place, r.Current, today.Max, today.Min, weather.FormatWeek(r))
}
