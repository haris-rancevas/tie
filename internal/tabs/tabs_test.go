package tabs

import (
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"ide/config"
	"ide/internal/editor"
)

const barWidth = 40

func barWithTabs(count int) *Bar {
	b := New()
	for i := range count {
		b.Add(editor.New(fmt.Sprintf("file%02d.go", i), "", config.Default().ResolvedSettings(), nil))
	}
	return b
}

func wheel(button tea.MouseButton) tea.MouseMsg {
	return tea.MouseMsg{Button: button, Action: tea.MouseActionPress}
}

func TestActiveTabIsKeptInView(t *testing.T) {
	b := barWithTabs(10)
	if view := ansi.Strip(b.View(barWidth)); !strings.Contains(view, "file09.go") {
		t.Fatalf("the newest, active tab should be visible: %q", view)
	}
}

func TestWheelScrollsByColumnsNotWholeTabs(t *testing.T) {
	b := barWithTabs(10)
	before := ansi.Strip(b.View(barWidth))
	b.Mouse(wheel(tea.MouseButtonWheelUp), 0)
	after := ansi.Strip(b.View(barWidth))
	if shift := strings.Index(after, "file09.go") - strings.Index(before, "file09.go"); shift != scrollColumns {
		t.Fatalf("one wheel step should shift %d columns, shifted %d:\n%q\n%q", scrollColumns, shift, before, after)
	}
	b.Mouse(wheel(tea.MouseButtonWheelRight), 0)
	if ansi.Strip(b.View(barWidth)) != before {
		t.Fatal("horizontal wheel should scroll back")
	}
}

func TestScrollStopsAtTheEdges(t *testing.T) {
	b := barWithTabs(10)
	for range 200 {
		b.Mouse(wheel(tea.MouseButtonWheelUp), 0)
	}
	if view := ansi.Strip(b.View(barWidth)); !strings.Contains(view, "file00.go") || len([]rune(view)) != barWidth {
		t.Fatalf("scrolling far left should stop at the first tab: %q", view)
	}
}
