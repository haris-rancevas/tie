package app

import (
	"os"
	"path/filepath"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

func TestChangingSyntaxThemeRecolorsOpenEditors(t *testing.T) {
	lipgloss.SetColorProfile(termenv.TrueColor)
	defer lipgloss.SetColorProfile(termenv.Ascii)
	m, dir, _ := setup(t)
	path := filepath.Join(dir, "x.go")
	os.WriteFile(path, []byte("package x\n\nfunc main() {}\n"), 0o644)
	m.Open(path)
	before := m.View()
	changed := m.cfg.Settings
	changed.SyntaxTheme = "github"
	m.applySettings(changed)
	if m.View() == before {
		t.Fatal("switching the syntax theme should recolor the code")
	}
}

func TestSyntaxThemeChangedThroughSettingsDialog(t *testing.T) {
	m := openA(t)
	m.Update(key(tea.KeyCtrlO))
	m.View()
	for _, k := range []tea.KeyType{tea.KeyTab, tea.KeyDown, tea.KeyRight, tea.KeyCtrlS} {
		m.Update(key(k))
		m.View()
	}
	if m.cfg.Settings.SyntaxTheme == "monokai" {
		t.Fatalf("theme still %q", m.cfg.Settings.SyntaxTheme)
	}
	t.Logf("theme now %q", m.cfg.Settings.SyntaxTheme)
}
