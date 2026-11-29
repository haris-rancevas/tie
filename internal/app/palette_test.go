package app

import (
	"os"
	"path/filepath"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func typeInto(m *Model, text string) {
	for _, r := range text {
		m.Update(key(tea.KeyRunes, r))
	}
}

func TestPaletteOpensFiles(t *testing.T) {
	m, dir, _ := setup(t)
	m.Update(key(tea.KeyCtrlP))
	typeInto(m, "b.txt")
	m.Update(key(tea.KeyEnter))
	if m.palette != nil || m.activeEditor() == nil || m.activeEditor().Path != filepath.Join(dir, "b.txt") {
		t.Fatal("palette should open the chosen file and close")
	}
}

func TestPaletteRunsCommands(t *testing.T) {
	m := openA(t)
	m.Update(key(tea.KeyCtrlP))
	typeInto(m, ">select all")
	m.Update(key(tea.KeyEnter))
	if m.activeEditor().Buf.SelectedText() != "hello foo\n" {
		t.Fatal("command should run")
	}
}

func TestPaletteButtonAndGoToLine(t *testing.T) {
	m, dir, _ := setup(t)
	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("1\n2\n3\n"), 0o644)
	m.Update(key(tea.KeyEnter))
	m.Update(tea.WindowSizeMsg{Width: 140, Height: 20})
	clickStatus(t, m, "Palette")
	if m.palette == nil {
		t.Fatal("palette button should open the palette")
	}
	m.Update(key(tea.KeyEsc))
	m.runAction("goToLine")
	typeInto(m, "3")
	m.Update(key(tea.KeyEnter))
	if m.activeEditor().Buf.Cursor.Row != 2 {
		t.Fatalf("cursor %v", m.activeEditor().Buf.Cursor)
	}
}
