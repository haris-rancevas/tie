package menubar

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"

	"tie/config"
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

func TestTheRowFillsTheBarsArea(t *testing.T) {
	b := barWithButton()

	if got := lipgloss.Width(b.View()); got != areaWidth {
		t.Fatalf("row %d wide, want the area's %d", got, areaWidth)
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

func TestBothColumnsOfPaletteGraphicOpenIt(t *testing.T) {
	cfg := config.Default().Icons
	defer icons.Configure(cfg)
	cfg.UI.Palette = "[]"
	icons.Configure(cfg)
	b := barWithButton()
	if got := lipgloss.Width(b.View()); got != areaWidth {
		t.Fatalf("bar width %d, want %d", got, areaWidth)
	}
	for x := buttonAt - 3; x <= buttonAt; x++ {
		if answer(&b, pointerOn(x, tea.MouseActionPress)) != (OpenPalette{}) {
			t.Fatalf("palette column %d is not clickable", x)
		}
	}
	for _, x := range []int{buttonAt - 4, buttonAt + 1} {
		if answer(&b, pointerOn(x, tea.MouseActionPress)) != nil {
			t.Fatalf("palette extends into padding at %d", x)
		}
	}
}

func TestTextPaletteButtonIncludesItsPadding(t *testing.T) {
	b := barWithButton()
	for x := buttonAt - 4; x <= buttonAt; x++ {
		if answer(&b, pointerOn(x, tea.MouseActionPress)) != (OpenPalette{}) {
			t.Fatalf("palette button did not open at column %d", x)
		}
	}
	if answer(&b, pointerOn(buttonAt-5, tea.MouseActionPress)) != nil {
		t.Fatal("padding before the button captured the pointer")
	}
}

func TestThePaletteButtonIsFilledWhileHoveredAndBrighterWhileOpen(t *testing.T) {
	defer lipgloss.SetColorProfile(lipgloss.ColorProfile())
	lipgloss.SetColorProfile(termenv.TrueColor)
	b := barWithButton()
	check := func(state icons.ButtonState) {
		t.Helper()
		if !strings.HasSuffix(b.View(), icons.PaletteButton(state)+strings.Repeat(" ", ui.EdgeMargin)) {
			t.Errorf("palette button should be in state %d in %q", state, b.View())
		}
	}
	check(icons.ButtonIdle)
	b.Update(pointerOn(buttonAt, tea.MouseActionMotion))
	check(icons.ButtonHovered)
	b.Update(pointerOn(buttonAt, tea.MouseActionPress))
	b.Update(pointerOn(buttonAt-10, tea.MouseActionMotion))
	check(icons.ButtonActive)
	b.Update(Closed{})
	check(icons.ButtonIdle)
}
