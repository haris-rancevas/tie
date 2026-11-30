package app

import (
	"strings"

	"github.com/alecthomas/chroma/v2/styles"
	tea "github.com/charmbracelet/bubbletea"
	"ide/internal/ui"

	"ide/config"
	"ide/internal/editor"
	"ide/internal/settings"
	"ide/internal/theme"
)

func (m *Model) openSettings() tea.Cmd {
	if m.settings != nil {
		m.settings = nil
		return nil
	}
	m.clearHover()
	m.settings = settings.New(m.cfg, m.settingChoiceSets())
	m.settings.SetPreview(m.codePreview)
	m.setFocus(focusTree)
	return nil
}

func (m *Model) codePreview(width int) string {
	sample := config.PreviewSample()
	e := editor.New(config.PreviewSampleName, sample, m.cfg.ResolvedSettings(), nil)
	e.SetSize(width, strings.Count(sample, "\n"))
	return e.View(false)
}

func (m *Model) settingChoiceSets() map[string][]string {
	return map[string][]string{
		"syntaxThemes": append([]string{autoSyntaxTheme}, styles.Names()...),
		"themes":       m.cfg.ThemeNames(),
	}
}

const autoSyntaxTheme = "auto"

func (m *Model) updateSettings(msg tea.Msg) tea.Cmd {
	var cmd tea.Cmd
	if m.settings.Update(msg) {
		before := m.cfg.Settings
		m.applyKeymap(m.settings.Keymap())
		m.applySettings(m.settings.Settings())
		cmd = repaintIfRecolored(before, m.cfg.Settings)
	}
	if m.settings.Closed() {
		m.settings = nil
	}
	return cmd
}

func repaintIfRecolored(before, after config.Settings) tea.Cmd {
	if before.Theme != after.Theme || before.SyntaxTheme != after.SyntaxTheme {
		return tea.ClearScreen
	}
	return nil
}

func (m *Model) settingsMouse(msg tea.MouseMsg) tea.Cmd {
	msg.X -= m.settingsPageX()
	msg.Y -= bodyTop
	return m.updateSettings(msg)
}

func (m *Model) settingsPageX() int { return m.editorX() + sidebarPadding }

func (m *Model) settingsSidebarMouse(msg tea.MouseMsg) {
	onBack := m.onSettingsBack(msg.X, msg.Y)
	m.settingsBackHover = onBack
	switch {
	case !ui.IsLeftClick(msg):
	case onBack:
		m.settings = nil
	default:
		m.settings.SelectSection(msg.Y - treeTop)
	}
}

func (m *Model) applySettings(s config.Settings) {
	m.cfg.Settings = s
	theme.Apply(m.cfg.ActiveTheme())
	for _, e := range m.tabs.Editors {
		e.ApplySettings(m.cfg.ResolvedSettings())
	}
	m.tree.ShowHidden, m.tree.ShowIgnored = s.ShowHiddenFiles, s.ShowIgnored
	m.tree.Refresh()
	m.resize()
	m.saveSettings(s)
}

func (m *Model) applyKeymap(k config.Keymap) {
	m.cfg.Keymap = k
	for _, e := range m.tabs.Editors {
		e.SetKeymap(k.Editor)
	}
	m.tree.SetKeymap(k.Tree)
	if m.cfg.Dir == "" {
		return
	}
	if err := config.SaveKeymap(m.cfg.Dir, k); err != nil {
		m.status = "keybindings not saved: " + err.Error()
	}
}

func (m *Model) saveSettings(s config.Settings) {
	if m.cfg.Dir == "" {
		return
	}
	if err := config.SaveSettings(m.cfg.Dir, s); err != nil {
		m.status = "settings not saved: " + err.Error()
	}
}
