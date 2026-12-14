package menubar

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"

	"tie/internal/ui"
	"tie/internal/ui/icons"
)

const (
	buttonAt  = 30
	areaWidth = buttonAt + 1 + ui.EdgeMargin
)

func barWithButton() Model {
	b := New([]string{"File", "Edit"})
	b.SetArea(ui.Area{W: areaWidth, H: Height})
	b.View()

	return b
}

func pointerOn(x int, action tea.MouseAction) tea.MouseMsg {
	return tea.MouseMsg{X: x, Y: 0, Action: action, Button: tea.MouseButtonLeft}
}

func editX(b *Model) int { return strings.Index(drawn(b), "Edit") }

func answer(b *Model, msg tea.Msg) tea.Msg {
	if reply := b.Update(msg); len(reply.Msgs) == 1 {
		return reply.Msgs[0]
	}

	return nil
}

func TestClickingATitleAsksToOpenItsMenu(t *testing.T) {
	b := barWithButton()

	if got := answer(&b, pointerOn(editX(&b), tea.MouseActionPress)); got != (OpenMenu{Index: 1, X: editX(&b) - TitlePadding}) {
		t.Fatalf("click on Edit sent %#v, want OpenMenu for Edit", got)
	}
}

func TestClickingThePaletteButtonAsksToOpenThePalette(t *testing.T) {
	b := barWithButton()
	row := b.View()

	if !strings.Contains(row, icons.UI().Palette) {
		t.Fatalf("row %q has no palette button", row)
	}

	if got := answer(&b, pointerOn(buttonAt, tea.MouseActionPress)); got != (OpenPalette{}) {
		t.Fatalf("click on the button sent %#v, want OpenPalette", got)
	}
}

func TestPointerLeavingTheBarClearsTheHoveredTitle(t *testing.T) {
	lipgloss.SetColorProfile(termenv.TrueColor)
	defer lipgloss.SetColorProfile(termenv.Ascii)

	b := barWithButton()
	resting := b.View()
	move := tea.MouseMsg{X: editX(&b), Action: tea.MouseActionMotion, Button: tea.MouseButtonNone}
	b.Update(move)

	if b.View() == resting {
		t.Fatal("hovering Edit should highlight it")
	}

	b.Update(ui.Away(move))

	if got := b.View(); got != resting {
		t.Fatalf("after the pointer left, row %q, want %q", got, resting)
	}
}

func TestPointerLeavingTheBarClearsTheHoveredButton(t *testing.T) {
	lipgloss.SetColorProfile(termenv.TrueColor)
	defer lipgloss.SetColorProfile(termenv.Ascii)

	b := barWithButton()
	resting := b.View()
	move := tea.MouseMsg{X: buttonAt, Action: tea.MouseActionMotion, Button: tea.MouseButtonNone}
	b.Update(move)

	if b.View() == resting {
		t.Fatal("hovering the button should highlight it")
	}

	b.Update(ui.Away(move))

	if got := b.View(); got != resting {
		t.Fatalf("after the pointer left, row %q, want %q", got, resting)
	}
}

func TestTheRowFillsTheBarsAreaAndTitlesShowAHand(t *testing.T) {
	b := barWithButton()

	if got := lipgloss.Width(b.View()); got != areaWidth {
		t.Fatalf("row %d wide, want the area's %d", got, areaWidth)
	}

	if b.Pointer(editX(&b), 0) != ui.PointerHand || b.Pointer(0, 0) != ui.PointerDefault {
		t.Fatal("titles and the button show a hand, the padding does not")
	}
}

func TestClickingTheSameTitleTwiceClosesIt(t *testing.T) {
	b := barWithButton()
	click := pointerOn(editX(&b), tea.MouseActionPress)
	answer(&b, click)

	if got := answer(&b, click); got != nil {
		t.Fatalf("second click reopened the menu with %v", got)
	}
}
