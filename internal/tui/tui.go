// Package tui renders trovoada's interactive terminal view.
package tui

import (
	"context"
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"trovoada/internal/weather"
)

// FetchFunc loads a place label and its weather report.
type FetchFunc func(ctx context.Context) (place string, r weather.Report, err error)

type loadedMsg struct {
	place string
	r     weather.Report
	err   error
}

// Model is the Bubble Tea model.
type Model struct {
	fetch   FetchFunc
	loading bool
	place   string
	report  weather.Report
	err     error
}

// New returns a model that fetches via fetch.
func New(fetch FetchFunc) Model { return Model{fetch: fetch, loading: true} }

func (m Model) load() tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		place, r, err := m.fetch(ctx)
		return loadedMsg{place, r, err}
	}
}

func (m Model) Init() tea.Cmd { return m.load() }

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case loadedMsg:
		m.loading = false
		m.place, m.report, m.err = msg.place, msg.r, msg.err
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "esc", "ctrl+c":
			return m, tea.Quit
		case "r":
			if !m.loading {
				m.loading = true
				return m, m.load()
			}
		}
	}
	return m, nil
}

var (
	title = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("12"))
	temp  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("11")).Padding(1, 0)
	dim   = lipgloss.NewStyle().Foreground(lipgloss.Color("8"))
	bad   = lipgloss.NewStyle().Foreground(lipgloss.Color("9"))
)

func (m Model) View() string {
	help := dim.Render("r refresh · q quit")
	switch {
	case m.loading:
		return "\n  " + dim.Render("Loading…") + "\n\n  " + help + "\n"
	case m.err != nil:
		return "\n  " + bad.Render("Error: "+m.err.Error()) + "\n\n  " + help + "\n"
	}
	today := m.report.Days[0]
	week := strings.ReplaceAll(weather.FormatWeek(m.report), "\n", "\n  ")
	return fmt.Sprintf("\n  %s\n  %s\n  max %.1f°C · min %.1f°C\n\n  %s\n\n  %s\n",
		title.Render("trovoada · "+m.place),
		temp.Render(fmt.Sprintf("%.1f°C", m.report.Current)),
		today.Max, today.Min, week, help)
}
