package app

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

const findKeyBudget = raceSlowdown * 30 * time.Millisecond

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

func timeKey(m *Model, msg tea.KeyMsg) time.Duration {
	start := time.Now()
	m.Update(msg)
	m.View()
	return time.Since(start)
}

func TestFindKeepsUpWithTypingAndEnterInALargeFile(t *testing.T) {
	m, dir, _ := setup(t)
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 30})
	deliver(m, m.Open(writeCoverageJSON(t, dir)))
	m.setFocus(focusEditor)
	m.View()
	m.Update(key(tea.KeyCtrlF))
	for _, r := range "endOffset" {
		if took := timeKey(m, key(tea.KeyRunes, r)); took > findKeyBudget {
			t.Fatalf("typing %q took %v", r, took)
		}
	}
	for range 5 {
		if took := timeKey(m, key(tea.KeyEnter)); took > findKeyBudget {
			t.Fatalf("jumping to the next match took %v", took)
		}
	}
	if !strings.Contains(screenText(m), "Find: endOffset") {
		t.Fatalf("find bar:\n%s", screenText(m))
	}
}
