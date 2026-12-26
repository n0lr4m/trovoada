package weather

import (
	"fmt"
	"strings"
)

// FormatWeek renders one plain-text row per forecast day.
func FormatWeek(r Report) string {
	rows := make([]string, len(r.Days))
	for i, d := range r.Days {
		label := d.Date.Format("Mon 02")
		if i == 0 {
			label = "Today"
		}
		rain := "–"
		if d.RainPct != nil {
			rain = fmt.Sprintf("%d%%", *d.RainPct)
		}
		rows[i] = fmt.Sprintf("%-7s %5.1f° / %5.1f°  %-14s %4s",
			label, d.Min, d.Max, Describe(d.Code), rain)
	}
	return strings.Join(rows, "\n")
}
