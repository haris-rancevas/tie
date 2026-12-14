package window_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"

	"tie/config"
	"tie/internal/app/internal/testkit"
	"tie/internal/ui/theme"
)

func TestChangingSyntaxThemeRecolorsOpenEditors(t *testing.T) {
	lipgloss.SetColorProfile(termenv.TrueColor)
	defer lipgloss.SetColorProfile(termenv.Ascii)
	m, dir, _ := testkit.Setup(t)
	path := filepath.Join(dir, "x.go")
	os.WriteFile(path, []byte("package x\n\nfunc main() {}\n"), 0o644)
	m.Session.Open(path)
	before := m.View()
	changed := m.Cfg.Settings
	changed.SyntaxTheme = "github"
	m.ApplySettings(changed)

	if m.View() == before {
		t.Fatal("switching the syntax theme should recolor the code")
	}
}

func TestSyntaxThemeChangedThroughSettingsDialog(t *testing.T) {
	m := testkit.OpenA(t)
	m.Update(testkit.Key(tea.KeyCtrlO))
	m.View()
	before := m.Cfg.Settings.SyntaxTheme

	for _, k := range []tea.KeyType{tea.KeyDown, tea.KeyRight} {
		m.Update(testkit.Key(k))
		m.View()
	}

	if m.Cfg.Settings.SyntaxTheme == before {
		t.Fatalf("syntax theme still %q", m.Cfg.Settings.SyntaxTheme)
	}
}

func TestThemeBackgroundIsPaintedEverywhere(t *testing.T) {
	lipgloss.SetColorProfile(termenv.TrueColor)
	defer lipgloss.SetColorProfile(termenv.Ascii)
	m := testkit.OpenA(t)
	m.Cfg.Theme.Background = "#ffffff"
	m.ApplySettings(m.Cfg.Settings)
	defer theme.Apply(config.Default().Theme)
	view := m.View()
	background := "\x1b[48;2;255;255;255m"

	if !strings.HasPrefix(view, background) {
		t.Fatalf("screen should start on the theme background: %q", view[:20])
	}

	inner := strings.TrimSuffix(view, "\x1b[0m")

	if strings.Count(inner, "\x1b[0m") != strings.Count(inner, "\x1b[0m"+background) {
		t.Fatal("every reset inside the screen must restore the theme background")
	}
}

func TestChangingTheThemeRepaintsTheWholeScreen(t *testing.T) {
	m := testkit.OpenA(t)
	m.Update(testkit.Key(tea.KeyCtrlO))
	m.View()
	m.Update(testkit.Key(tea.KeyDown))
	m.Update(testkit.Key(tea.KeyEnter))
	m.View()
	before := m.Cfg.Settings.SyntaxTheme

	if _, cmd := m.Update(testkit.Key(tea.KeyDown)); cmd != nil || m.Cfg.Settings.SyntaxTheme != before {
		t.Fatal("browsing choices should only change the settings preview, not the IDE")
	}

	m.View()
	_, cmd := m.Update(testkit.Key(tea.KeyEnter))

	if cmd == nil || fmt.Sprint(cmd()) != fmt.Sprint(tea.ClearScreen()) {
		t.Fatal("picking a theme should clear the screen so unchanged rows repaint")
	}

	defer m.ApplySettings(config.Default().Settings)
}

func TestDefaultThemeModalsUseTheQuietBorderColor(t *testing.T) {
	lipgloss.SetColorProfile(termenv.TrueColor)
	defer lipgloss.SetColorProfile(termenv.Ascii)
	m := testkit.OpenSettingsModal(t)
	_, y := testkit.LinkCell(t, m, "╭")
	top := strings.Split(m.View(), "\n")[y]
	sequence := func(c lipgloss.Color) string { return lipgloss.ColorProfile().Color(string(c)).Sequence(false) }

	if !strings.Contains(top, sequence(theme.Border)) || strings.Contains(top, sequence(theme.Accent)) {
		t.Fatal("the Default theme's modal border should be its grey border color, not the blue accent")
	}
}
