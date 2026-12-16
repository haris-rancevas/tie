package breadcrumbs

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"

	"tie/internal/ui"
	"tie/internal/ui/theme"
)

func TestASeparatorStaysHighlightedWhileItsListIsOpen(t *testing.T) {
	lipgloss.SetColorProfile(termenv.TrueColor)
	browsing := false
	m := New("/project", func() string { return "/project/docs/guide.md" }, func() bool { return browsing })
	m.SetArea(ui.Area{W: 40, H: 1})
	highlight := strings.TrimSuffix(termenv.TrueColor.Color(string(theme.CrumbHover)).Sequence(true), "m")
	separator := len("project ")

	m.Update(tea.MouseMsg{X: separator, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft})
	browsing = true
	m.Update(tea.MouseMsg{X: 39, Action: tea.MouseActionMotion})

	if !strings.Contains(m.View(), highlight) {
		t.Fatal("the separator should keep its fill while its list is open")
	}

	browsing = false

	if strings.Contains(m.View(), highlight) {
		t.Fatal("the separator should clear once its list closes")
	}
}
