package completion

import (
	"slices"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"tie/internal/lsp"
	"tie/internal/theme"
)

const (
	maxRows      = 8
	maxLabel     = 40
	kindGap      = "  "
	labelOverrun = "…"
)

type Outcome int

const (
	Ignored Outcome = iota
	Moved
	Accepted
	Dismissed
	ToggleDetails
)

type Model struct {
	all    []lsp.CompletionItem
	shown  []lsp.CompletionItem
	cursor int
	top    int
}

func New(items []lsp.CompletionItem, prefix string) *Model {
	m := &Model{all: items}
	if !m.Filter(prefix) {
		return nil
	}
	return m
}

func (m *Model) Filter(prefix string) bool {
	prefix = strings.ToLower(prefix)
	var exact, starts, contains []lsp.CompletionItem
	for _, item := range m.all {
		label := strings.ToLower(item.Label)
		switch {
		case label == prefix:
			exact = append(exact, item)
		case strings.HasPrefix(label, prefix):
			starts = append(starts, item)
		case strings.Contains(label, prefix):
			contains = append(contains, item)
		}
	}
	m.shown, m.cursor, m.top = slices.Concat(exact, starts, contains), 0, 0
	return len(m.shown) > 0
}

func (m *Model) Chosen() lsp.CompletionItem { return m.shown[m.cursor] }

func (m *Model) Describe(described lsp.CompletionItem) {
	for _, list := range [][]lsp.CompletionItem{m.all, m.shown} {
		for i, item := range list {
			if item.Label == described.Label && item.Kind == described.Kind {
				list[i] = described
			}
		}
	}
}

func (m *Model) Key(msg tea.KeyMsg) Outcome {
	switch msg.String() {
	case "up":
		m.move(-1)
		return Moved
	case "down":
		m.move(1)
		return Moved
	case "tab", "enter":
		return Accepted
	case "esc":
		return Dismissed
	case "ctrl+@":
		return ToggleDetails
	}
	return Ignored
}

func (m *Model) move(step int) {
	m.cursor = (m.cursor + step + len(m.shown)) % len(m.shown)
	m.top = min(m.top, m.cursor)
	m.top = max(m.top, m.cursor-maxRows+1)
}

func (m *Model) View(details string) string {
	list := m.list()
	if details == "" {
		return list
	}
	lines := strings.Split(details, "\n")
	if len(lines) > maxRows {
		lines = append(lines[:maxRows-1], labelOverrun)
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, list, box().Render(strings.Join(lines, "\n")))
}

func box() lipgloss.Style { return theme.Modal().Padding(0, 1) }

func (m *Model) list() string {
	visible := m.shown[m.top:min(len(m.shown), m.top+maxRows)]
	labelWidth, kindWidth := 0, 0
	for _, item := range visible {
		labelWidth = max(labelWidth, min(maxLabel, lipgloss.Width(item.Label)))
		kindWidth = max(kindWidth, lipgloss.Width(item.Kind))
	}
	rows := make([]string, len(visible))
	for i, item := range visible {
		row := lipgloss.NewStyle()
		if m.top+i == m.cursor {
			row = row.Background(theme.SelBg)
		}
		label := ansi.Truncate(item.Label, maxLabel, labelOverrun)
		rows[i] = row.Width(labelWidth).Render(label) + row.Render(kindGap) + row.Foreground(theme.Muted).Width(kindWidth).Render(item.Kind)
	}
	return box().Render(strings.Join(rows, "\n"))
}
