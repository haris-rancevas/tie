package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi/kitty"

	"tie/internal/core/diag"
	"tie/internal/ui/icons"
	"tie/internal/ui/theme"
)

func SeverityGlyph(s diag.Severity) string {
	if s == diag.SevError {
		return icons.UI().Errors
	}

	return icons.UI().Warnings
}

func SeverityStyle(s diag.Severity) lipgloss.Style {
	return lipgloss.NewStyle().Foreground(SeverityColor(s))
}

func SeverityColor(s diag.Severity) lipgloss.Color {
	switch s {
	case diag.SevError:
		return theme.ErrorFg
	case diag.SevWarning:
		return theme.WarnFg
	case diag.SevInfo:
		return theme.Accent
	default:
		return theme.Muted
	}
}

func Count(glyph, text string, color lipgloss.Color, around lipgloss.Style) string {
	return around.Foreground(color).Render(CountLabel(glyph, text))
}

func CountLabel(glyph, text string) string {
	if strings.ContainsRune(glyph, kitty.Placeholder) {
		return glyph + text
	}

	return icons.Label(glyph, text)
}
