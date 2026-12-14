package media

import (
	"io"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"tie/internal/ui/media/internal/graphics"
)

func TestSpaceTogglesAnAnimationsPlay(t *testing.T) {
	v, _ := openGIF(t, graphics.NewKitty(io.Discard, false))
	slot := NewSlot(func() *Viewer { return v })
	space := tea.KeyMsg{Type: tea.KeySpace, Runes: []rune(" ")}
	paused := slot.Update(space)
	resumed := slot.Update(space)

	if paused.Cmd != nil || resumed.Cmd == nil {
		t.Fatal("space should pause the animation, then schedule its next frame again")
	}
}
