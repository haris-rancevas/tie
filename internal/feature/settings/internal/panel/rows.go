package panel

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"tie/internal/ui/icons"
	"tie/internal/ui/theme"
)

func (p *Model) note(i int, r row) string {
	switch {
	case r.kind == rowSetting:
		return r.item.Description
	case i != p.selected:
		return ""
	case p.recording:
		return "Press the new key, or esc to cancel"
	case p.message != "":
		return p.message
	case r.binding.IsClick():
		return "Modifier held while clicking"
	default:
		return "Press enter or click to set a new key"
	}
}

func (p *Model) rowStyle(i int, focused bool) lipgloss.Style {
	switch {
	case i == p.selected && focused:
		return lipgloss.NewStyle().Foreground(theme.Accent).Bold(true)
	case i == p.selected:
		return lipgloss.NewStyle().Foreground(theme.Accent)
	default:
		return lipgloss.NewStyle().Foreground(theme.Fg)
	}
}

const (
	itemGap  = 1
	groupGap = 2
)

func (p *Model) rule(width int) line {
	text := strings.Repeat(" ", sideMargin) + strings.Repeat(icons.UI().Rule, max(0, width-2*sideMargin))

	return line{lipgloss.NewStyle().Foreground(theme.Border).Render(text), -1, false}
}

func blankLines(count int) []line {
	blank := make([]line, count)

	for i := range blank {
		blank[i] = line{"", -1, false}
	}

	return blank
}

func wrap(text string, width int) []string {
	if strings.TrimSpace(text) == "" {
		return nil
	}

	return strings.Split(ansi.Wordwrap(text, width, ""), "\n")
}
