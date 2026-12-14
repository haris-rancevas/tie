package tabs

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"

	"tie/internal/ui/fade"
)

func TestEdgesFadeOnlyWhereTabsAreHidden(t *testing.T) {
	lipgloss.SetColorProfile(termenv.TrueColor)
	defer lipgloss.SetColorProfile(termenv.Ascii)
	faintest, _ := fade.Color(0, fade.Width)
	mark := lipgloss.NewStyle().Foreground(faintest).Render("x")
	sequence := mark[:strings.Index(mark, "x")]
	faded := func(view string) (left, right bool) {
		first := strings.Index(view, sequence)

		return first >= 0 && first < len(sequence)+8, strings.LastIndex(view, sequence) > len(view)/2
	}

	b := barWithTabs(10)

	if left, right := faded(b.render(barWidth)); !left || right {
		t.Fatalf("scrolled to the newest tab: left fade %v, right fade %v", left, right)
	}

	for range 200 {
		b.mouse(wheel(tea.MouseButtonWheelUp), 0)
	}

	if left, right := faded(b.render(barWidth)); left || !right {
		t.Fatalf("scrolled to the start: left fade %v, right fade %v", left, right)
	}
}
