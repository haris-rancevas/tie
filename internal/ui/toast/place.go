package toast

import (
	"github.com/charmbracelet/lipgloss"

	"tie/internal/ui/overlay"
)

func (t *Toast) Place(screen string, width int) string {
	if !t.Visible() {
		return screen
	}

	box := t.View()

	return overlay.Draw(screen, box, overlay.FitX(box, t.x, width), max(0, t.y-lipgloss.Height(box)))
}
