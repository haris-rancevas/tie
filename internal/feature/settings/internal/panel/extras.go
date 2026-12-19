package panel

import (
	"slices"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"tie/internal/ui/icons"
	"tie/internal/ui/theme"
)

const previewTitle = "Preview"

var margin = strings.Repeat(" ", sideMargin)

func (p *Model) previewLines(width int) []line {
	lines := p.extraHeading(width, margin+muted(previewTitle))

	for _, text := range strings.Split(p.preview(width-2*sideMargin), "\n") {
		lines = append(lines, line{margin + text, -1, false})
	}

	return lines
}

// changelogLines shows each release under its own version, or just this build's version when there are no notes.
func (p *Model) changelogLines(width int) []line {
	if len(p.changelog) == 0 {
		return p.extraHeading(width, margin+versionLabel+p.version)
	}

	var lines []line

	for _, release := range p.changelog {
		lines = append(lines, p.extraHeading(width, margin+versionLabel+release.Version)...)

		for _, change := range release.Changes {
			lines = append(lines, bulletLines(change, width)...)
		}
	}

	return lines
}

func (p *Model) extraHeading(width int, heading string) []line {
	gap := blankLines(itemGap)

	return slices.Concat(gap, []line{p.rule(width)}, gap, []line{{heading, -1, false}}, gap)
}

func bulletLines(change string, width int) []line {
	marker := icons.UI().Bullet + " "
	markerWidth := ansi.StringWidth(marker)
	hang := strings.Repeat(" ", markerWidth)
	var lines []line

	for i, text := range wrap(change, width-2*sideMargin-markerWidth) {
		lead := hang

		if i == 0 {
			lead = marker
		}

		lines = append(lines, line{margin + muted(lead+text), -1, false})
	}

	return lines
}

func muted(s string) string { return lipgloss.NewStyle().Foreground(theme.Muted).Render(s) }
