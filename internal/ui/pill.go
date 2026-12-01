package ui

import (
	"github.com/charmbracelet/lipgloss"

	"ide/internal/icons"
	"ide/internal/theme"
)

func Pill(text string, color lipgloss.Color, around lipgloss.Style) string {
	end := around.Foreground(color)
	body := lipgloss.NewStyle().Background(color).Foreground(theme.DarkText)
	return end.Render(icons.UI().PillLeft) + body.Render(text) + end.Render(icons.UI().PillRight)
}
