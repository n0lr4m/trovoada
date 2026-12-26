package tui

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"trovoada/internal/weather"
)

var sample = weather.Report{Current: 20, Days: []weather.Day{
	{Date: time.Date(2026, 12, 25, 0, 0, 0, 0, time.UTC), Max: 25, Min: 15, Code: 0},
	{Date: time.Date(2026, 12, 26, 0, 0, 0, 0, time.UTC), Max: 27, Min: 16, Code: 63},
}}

func ok(context.Context) (string, weather.Report, error) {
	return "Lisbon, Portugal", sample, nil
}

func TestLoadedView(t *testing.T) {
	m := New(ok)
	if !strings.Contains(m.View(), "Loading") {
		t.Error("expected loading view")
	}
	next, _ := m.Update(m.Init()())
	v := next.(Model).View()
	for _, want := range []string{"Lisbon, Portugal", "20.0°C", "max 25.0°C", "min 15.0°C", "Today", "Sat 26", "Rain"} {
		if !strings.Contains(v, want) {
			t.Errorf("view missing %q:\n%s", want, v)
		}
	}
}

func TestErrorView(t *testing.T) {
	m := New(func(context.Context) (string, weather.Report, error) {
		return "", weather.Report{}, errors.New("boom")
	})
	next, _ := m.Update(m.Init()())
	if !strings.Contains(next.(Model).View(), "boom") {
		t.Error("expected error in view")
	}
}

func TestKeys(t *testing.T) {
	m := New(ok)
	next, _ := m.Update(m.Init()())
	if _, cmd := next.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}}); cmd == nil {
		t.Error("q should quit")
	}
	n2, cmd := next.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'r'}})
	if cmd == nil || !n2.(Model).loading {
		t.Error("r should trigger reload")
	}
}
