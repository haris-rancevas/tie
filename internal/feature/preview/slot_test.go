package preview

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"

	"tie/internal/feature/editor"
	"tie/internal/ui"
	"tie/internal/ui/fade"
	"tie/internal/ui/icons"
)

const slotWidth = 60

var slotArea = ui.Area{X: 4, Y: 2, W: slotWidth, H: 20}

func TestClickingALinkInThePreviewFocusesAndFollowsIt(t *testing.T) {
	pane, e := paneFor(t, "doc.md", "see [other](other.md)\n", slotWidth)
	set := &Set{panes: map[*editor.Model]*Pane{e: pane}}
	slot := NewSlot(set, func() *editor.Model { return e })
	slot.SetArea(slotArea)
	slot.View()
	x, y := find(t, pane, "other")
	reply := slot.Update(tea.MouseMsg{X: slotArea.X + x, Y: slotArea.Y + y, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft})

	if len(reply.Msgs) != 2 || reply.Msgs[0] != (ui.TakeFocus{}) || reply.Msgs[1] != (Follow{Target: filepath.Join(filepath.Dir(e.Path), "other.md")}) {
		t.Fatalf("reply %+v, want focus then follow other.md", reply.Msgs)
	}
}

func TestTheSwitcherOwnsOnlyItsButtons(t *testing.T) {
	_, e := paneFor(t, "doc.md", "# hi\n", slotWidth)
	set := NewSet()
	set.Opened(e)
	switcher := NewSwitcher(set, func() *editor.Model { return e })
	switcher.SetArea(ui.Area{W: slotWidth, H: 1})
	switcher.View()

	if !switcher.Owns(slotWidth-1, 0) || switcher.Owns(0, 0) {
		t.Fatal("the switcher should own its buttons at the right end and nothing else")
	}
}

const (
	codeBlock    = "make install"
	longDocLines = 60
	fadedRows    = 1
)

var downKey = tea.KeyMsg{Type: tea.KeyDown}

func slotShowing(t *testing.T, source string) (*Slot, *Pane) {
	t.Helper()
	pane, e := paneFor(t, "doc.md", source, slotWidth)
	slot := NewSlot(&Set{panes: map[*editor.Model]*Pane{e: pane}}, func() *editor.Model { return e })
	slot.SetArea(slotArea)
	slot.View()

	return slot, pane
}

func longDoc() string {
	var doc strings.Builder

	for i := range longDocLines {
		fmt.Fprintf(&doc, "line %d\n\n", i)
	}

	return doc.String()
}

func TestClickingACopyButtonAsksToCopyItsCode(t *testing.T) {
	slot, pane := slotShowing(t, "```sh\n"+codeBlock+"\n```\n")
	x, y := find(t, pane, icons.UI().Copy)
	at := tea.MouseMsg{X: slotArea.X + x, Y: slotArea.Y + y, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft}
	reply := slot.Update(at)

	if len(reply.Msgs) != 1 || reply.Msgs[0] != (CopyCode{Code: codeBlock, X: at.X, Y: at.Y}) {
		t.Fatalf("reply %+v, want %q copied at the click", reply.Msgs, codeBlock)
	}
}

func TestDownScrollsThePreview(t *testing.T) {
	slot, _ := slotShowing(t, longDoc())
	before := slot.View()
	slot.Update(downKey)

	if slot.View() == before {
		t.Fatal("down should scroll the preview")
	}
}

func TestPreviewPointsAHandOnlyAtLinks(t *testing.T) {
	slot, pane := slotShowing(t, "see [other](other.md)\n")
	x, y := find(t, pane, "other")

	if slot.Pointer(slotArea.X+x, slotArea.Y+y) != ui.PointerHand || slot.Pointer(slotArea.X, slotArea.Y) != ui.PointerDefault {
		t.Fatal("a link should show a hand, plain text the default pointer")
	}
}

func TestClickingTheCodeButtonSwitchesToTheSource(t *testing.T) {
	_, e := paneFor(t, "doc.md", "# hi\n", slotWidth)
	set := NewSet()
	set.Opened(e)
	switcher := NewSwitcher(set, func() *editor.Model { return e })
	switcher.SetArea(ui.Area{W: slotWidth, H: 1})
	switcher.View()
	switcher.Update(tea.MouseMsg{X: slotWidth - 2, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft})

	if set.For(e) != nil {
		t.Fatal("clicking the code button should show the source")
	}
}

func TestPreviewFadesItsBottomRowWhileMoreIsBelow(t *testing.T) {
	before := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.TrueColor)
	t.Cleanup(func() { lipgloss.SetColorProfile(before) })
	slot, _ := slotShowing(t, longDoc())
	faintest, _ := fade.Color(0, fadedRows)
	rows := strings.Split(slot.View(), "\n")

	if !strings.Contains(rows[len(rows)-1], termenv.TrueColor.Color(string(faintest)).Sequence(false)) {
		t.Fatalf("bottom row %q should be faded", rows[len(rows)-1])
	}
}
