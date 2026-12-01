package ui

import (
	"github.com/charmbracelet/lipgloss"

	"ide/internal/icons"
)

func Count(text string, color lipgloss.Color, around lipgloss.Style) string {
	return around.Foreground(color).Render(icons.UI().Problem + text)
}
