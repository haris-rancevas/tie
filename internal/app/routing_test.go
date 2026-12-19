package app_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"tie/internal/app/internal/testkit"
)

func TestClosingAnUnsavedTabAsksToSaveIt(t *testing.T) {
	m, dir, _ := testkit.Setup(t)
	testkit.KeepFromTree(m, 0)
	m.Update(testkit.Key(tea.KeyRunes, 'x'))
	m.View()
	closeX := testkit.FirstCloseX(t, m)
	m.Update(testkit.Click(closeX, testkit.TabBarY))

	if !strings.Contains(testkit.ScreenText(m), "Save changes to a.txt?") {
		t.Fatalf("closing an unsaved tab asks to save it:\n%s", testkit.ScreenText(m))
	}

	testkit.ClickText(t, m, "Cancel")

	if len(m.Docs.Tabs.Documents()) != 1 || m.Confirm != nil {
		t.Fatal("Cancel keeps the tab open")
	}

	m.Update(testkit.Click(closeX, testkit.TabBarY))
	m.Update(testkit.Key(tea.KeyEnter))

	if text, _ := os.ReadFile(filepath.Join(dir, "a.txt")); len(m.Docs.Tabs.Documents()) != 0 || !strings.HasPrefix(string(text), "x") {
		t.Fatalf("Save writes the file and closes the tab, file %q", text)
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

func TestCloseDialogActionsDoNothingWithoutAClosePending(t *testing.T) {
	m := testkit.OpenA(t)

	for _, action := range []string{"saveAndClose", "closeWithoutSaving"} {
		m.RunAction(action)
	}

	if len(m.Docs.Tabs.Documents()) != 1 {
		t.Fatal("the close dialog's actions should not close a tab on their own")
	}
}
