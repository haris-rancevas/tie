package app

import (
	"github.com/alecthomas/chroma/v2/styles"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"ide/config"
	"ide/internal/settings"
)

const settingsBadge = " ⚙ IDE "

func (m *Model) openSettings() tea.Cmd {
	m.clearHover()
	m.settings = settings.New(m.cfg.Settings, styles.Names())
	return m.settings.Init()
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
		m.applySettings(m.settings.Result())
	}
	m.settings = nil
}

func (m *Model) applySettings(s config.Settings) {
	m.cfg.Settings = s
	for _, e := range m.tabs {
		e.ApplySettings(s)
	}
	m.tree.ShowHidden = s.ShowHiddenFiles
	m.tree.Refresh()
	m.resize()
	m.saveSettings(s)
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
	box := m.settings.View()
	x := max(0, (m.w-lipgloss.Width(box))/2)
	y := max(0, (m.h-lipgloss.Height(box))/2)
	return overlay(screen, box, x, y)
}

func (m *Model) isGearClick(msg tea.MouseMsg) bool {
	return isLeftClick(msg) && msg.X < lipgloss.Width(settingsBadge)
}
