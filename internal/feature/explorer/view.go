package explorer

import (
	"path/filepath"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"tie/internal/ui"
	"tie/internal/ui/icons"
)

func (s *Model) View() string {
	gap := strings.Repeat("\n", HeaderHeight)
	content := s.header() + gap + s.model.View(s.focused())

	return lipgloss.NewStyle().
		Width(s.Area.W).Height(s.Area.H).MaxHeight(s.Area.H).PaddingLeft(s.inset).
		Render(content)
}

func (s *Model) header() string {
	glyph := icons.Leading(icons.UI().Files, lipgloss.NoColor{})
	edge := s.Area.W - 1 - ui.EdgeMargin
	room := edge - s.inset - lipgloss.Width(glyph)
	root := ansi.Truncate(filepath.Base(s.model.Root()), max(0, room), folderNameOverrun)

	return icons.SectionLabel(icons.UI().Files, root)
}
