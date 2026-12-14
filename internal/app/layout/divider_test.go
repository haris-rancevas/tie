package layout

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"tie/internal/ui"
)

func TestDragKeepsTheGrabOffsetAndCommitsOnRelease(t *testing.T) {
	divider := NewDivider()
	divider.SetArea(ui.Area{X: 30, W: 3, H: 20})
	divider.Update(tea.MouseMsg{X: 32, Button: tea.MouseButtonLeft, Action: tea.MouseActionPress})
	drag := tea.MouseMsg{X: 45, Button: tea.MouseButtonLeft, Action: tea.MouseActionMotion}

	if !divider.Captures(drag) {
		t.Fatal("drag should continue outside the divider")
	}

	reply := divider.Update(drag)

	if len(reply.Msgs) != 1 || reply.Msgs[0] != (Resize{Width: 43}) {
		t.Fatalf("moving the pointer by 13 columns gave %v", reply.Msgs)
	}

	reply = divider.Update(tea.MouseMsg{X: 46, Action: tea.MouseActionRelease})

	if len(reply.Msgs) != 1 || reply.Msgs[0] != (Resize{Width: 44, Finished: true}) || divider.Captures(drag) {
		t.Fatalf("release should finish at column 44, got %v", reply.Msgs)
	}
}
