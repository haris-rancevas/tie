package app_test

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"tie/internal/app/internal/testkit"
	"tie/internal/app/internal/window"
)

func TestClickingElsewhereCancelsThePendingClose(t *testing.T) {
	m := testkit.OpenA(t)
	m.Update(testkit.Key(tea.KeyRunes, 'x'))
	m.View()
	closeX := testkit.FirstCloseX(t, m)
	m.Update(testkit.Click(closeX, testkit.TabBarY))
	m.Update(testkit.Click(window.SidebarPadding+1, testkit.TreeY(0)))
	m.View()
	m.Update(testkit.Click(closeX, testkit.TabBarY))

	if len(m.Docs.Tabs.Documents()) != 1 {
		t.Fatal("a click elsewhere should cancel the pending close, so the next close asks again")
	}
}

func TestNextTabFromKeyboardAndPalette(t *testing.T) {
	m := testkit.OpenTwoTabs(t)
	m.Update(testkit.Key(tea.KeyCtrlCloseBracket))

	if !strings.Contains(testkit.ScreenText(m), "hello foo") {
		t.Fatal("Ctrl+] should wrap from b.txt to a.txt")
	}

	m.Update(testkit.Key(tea.KeyCtrlP))
	testkit.TypeInto(m, ">next tab")
	m.Update(testkit.Key(tea.KeyEnter))

	if !strings.Contains(testkit.ScreenText(m), "bbb") {
		t.Fatal("Next tab should return to b.txt")
	}
}

func TestDocumentShortcutsWithoutAnOpenTabKeepExplorerUsable(t *testing.T) {
	m, _, _ := testkit.Setup(t)
	for _, key := range []tea.KeyType{tea.KeyCtrlS, tea.KeyCtrlF, tea.KeyCtrlCloseBracket} {
		m.Update(testkit.Key(key))
	}

	m.Update(testkit.Key(tea.KeyEnter))
	if !strings.Contains(testkit.ScreenText(m), "hello foo") {
		t.Fatal("Enter should still open the selected file")
	}
}
