package app

import (
	"github.com/alecthomas/chroma/v2/styles"
	tea "github.com/charmbracelet/bubbletea"

	"ide/config"
	"ide/internal/settings"
	"ide/internal/theme"
)

func (m *Model) openSettings() tea.Cmd {
	m.clearHover()
	m.settings = settings.New(m.cfg, map[string][]string{
		"syntaxThemes": append([]string{"auto"}, styles.Names()...),
		"themes":       m.cfg.ThemeNames(),
	})
	return nil
}

func (m *Model) updateSettings(msg tea.Msg) tea.Cmd {
	cmd := m.settings.Update(msg)
	if m.settings.Done() {
		m.closeSettings()
	}
	return cmd
}

func (m *Model) closeSettings() {
	if m.settings.Saved() {
		m.applyKeymap(m.settings.Keymap())
		m.applySettings(m.settings.Settings())
	}
	m.settings = nil
}

func (m *Model) applySettings(s config.Settings) {
	m.cfg.Settings = s
	theme.Apply(m.cfg.ActiveTheme())
	for _, e := range m.tabs {
		e.ApplySettings(m.cfg.ResolvedSettings())
	}
	m.tree.ShowHidden, m.tree.ShowIgnored = s.ShowHiddenFiles, s.ShowIgnored
	m.tree.Refresh()
	m.resize()
	m.saveSettings(s)
}

func (m *Model) applyKeymap(k config.Keymap) {
	m.cfg.Keymap = k
	for _, e := range m.tabs {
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

func isBackgroundMsg(msg tea.Msg) bool {
	switch msg.(type) {
	case tea.WindowSizeMsg, lspStartedMsg, diagMsg, hoverTickMsg, hoverMsg, defMsg,
		gitStatusMsg, gitLinesMsg, gitTickMsg, diffMsg:
		return true
	}
	return false
}

func (m *Model) placeSettings(screen string) string {
	x, y := 2, menuBarHeight
	m.settings.SetBounds(x, y, m.w-2*x, m.h-menuBarHeight-1)
	return overlay(screen, m.settings.View(), x, y)
}
