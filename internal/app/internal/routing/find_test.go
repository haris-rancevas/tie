package routing_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"tie/internal/app/internal/routing"
	"tie/internal/app/internal/testkit"
	"tie/internal/app/internal/window"
	"tie/internal/ui/icons"
)

var findKeyBudget = raceSlowdown * sharedMachineSlowdown() * 50 * time.Millisecond

func sharedMachineSlowdown() time.Duration {
	if os.Getenv("CI") != "" {
		return 3
	}

	return 1
}

func writeCoverageJSON(t *testing.T, dir string) string {
	t.Helper()
	var b strings.Builder
	b.WriteString(`{"result":[`)

	for i := 0; b.Len() < 1800<<10; i++ {
		fmt.Fprintf(&b, `{"scriptId":"%d","url":"file:///src/module%d.js","functions":[{"functionName":"fn%d","ranges":[{"startOffset":0,"endOffset":%d,"count":1}],"isBlockCoverage":true}]},`, i, i, i, i*7)
	}

	b.WriteString(`{}]}`)
	path := filepath.Join(dir, "coverage.json")

	if err := os.WriteFile(path, []byte(b.String()), 0o644); err != nil {
		t.Fatal(err)
	}

	return path
}

func timeKey(m *routing.Model, msg tea.KeyMsg) time.Duration {
	start := time.Now()
	m.Update(msg)
	m.View()

	return time.Since(start)
}

func TestFindKeepsUpWithTypingAndEnterInALargeFile(t *testing.T) {
	m, dir, _ := testkit.Setup(t)
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 30})
	testkit.Deliver(m, m.Session.Open(writeCoverageJSON(t, dir)))
	m.SetFocus(window.FocusEditor)
	m.View()
	m.Update(testkit.Key(tea.KeyCtrlF))

	for _, r := range "endOffset" {
		if took := timeKey(m, testkit.Key(tea.KeyRunes, r)); took > findKeyBudget {
			t.Fatalf("typing %q took %v", r, took)
		}
	}

	for range 5 {
		if took := timeKey(m, testkit.Key(tea.KeyEnter)); took > findKeyBudget {
			t.Fatalf("jumping to the next match took %v", took)
		}
	}

	if !strings.Contains(testkit.ScreenText(m), "Find: endOffset") {
		t.Fatalf("find bar:\n%s", testkit.ScreenText(m))
	}
}

func clickFindArrow(t *testing.T, m *routing.Model, glyph string) {
	t.Helper()
	lines := testkit.ScreenLines(m)
	bar := lines[len(lines)-1]
	at := strings.Index(bar, glyph)

	if at < 0 {
		t.Fatalf("no %q in the find bar %q", glyph, bar)
	}

	m.Update(testkit.MouseAt(lipgloss.Width(bar[:at]), len(lines)-1, tea.MouseActionPress, tea.MouseButtonLeft))
}

func findBar(m *routing.Model) string {
	lines := testkit.ScreenLines(m)

	return lines[len(lines)-1]
}

func TestFindInAPreviewStaysThereAndCountsWhichMatchIsShown(t *testing.T) {
	m, dir, _ := testkit.Setup(t)
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 30})
	path := filepath.Join(dir, "data.json")
	os.WriteFile(path, []byte(`{"a":{"name":"haris"},"b":{"name":"Haris"}}`), 0o644)
	testkit.Deliver(m, m.Session.Open(path))
	m.SetFocus(window.FocusEditor)
	m.Update(testkit.Key(tea.KeyCtrlE))
	m.Update(testkit.Key(tea.KeyCtrlF))
	testkit.TypeInto(m, "haris")

	if bar := findBar(m); !strings.Contains(bar, "2 matches") {
		t.Fatalf("find bar %q", bar)
	}

	m.Update(testkit.Key(tea.KeyEnter))

	if m.Docs.Previews.For(m.Docs.Current()) == nil || !strings.Contains(findBar(m), "1 of 2") {
		t.Fatalf("enter stays in the preview on the first match, bar %q", findBar(m))
	}

	clickFindArrow(t, m, icons.UI().FindNext)

	if !strings.Contains(findBar(m), "2 of 2") {
		t.Fatalf("the down arrow goes to the next match, bar %q", findBar(m))
	}

	clickFindArrow(t, m, icons.UI().FindPrevious)

	if !strings.Contains(findBar(m), "1 of 2") {
		t.Fatalf("the up arrow goes back, bar %q", findBar(m))
	}
}

func TestFindInCodeCountsWhichMatchIsSelected(t *testing.T) {
	m := testkit.OpenA(t)
	m.Update(testkit.Key(tea.KeyCtrlF))
	testkit.TypeInto(m, "o")
	m.Update(testkit.Key(tea.KeyEnter))

	if bar := findBar(m); !strings.Contains(bar, "1 of 3") {
		t.Fatalf("find bar %q", bar)
	}

	testkit.TypeInto(m, "zz")

	if bar := findBar(m); !strings.Contains(bar, "No matches") {
		t.Fatalf("find bar %q", bar)
	}
}
