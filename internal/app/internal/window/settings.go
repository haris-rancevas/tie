package window

import (
	tea "github.com/charmbracelet/bubbletea"

	"tie/config"
	"tie/internal/feature/explorer"
	"tie/internal/feature/settings"
	"tie/internal/ui/media"
	"tie/internal/ui/theme"
)

func (m *Window) OpenSettings() tea.Cmd {
	if m.Settings != nil {
		m.Settings = nil

		return nil
	}

	m.ClearHover()
	m.Settings = settings.New(m.SupportedSettingsConfig(), m.Version)
	m.Settings.SetSize(m.W, m.H, sidebarHeaderHeight)
	m.SetFocus(FocusTree)

	return nil
}

const mediaQualityKey = "mediaQuality"

func (m *Window) SupportedSettingsConfig() *config.Config {
	cfg := *m.Cfg

	if !m.MediaFiles {
		cfg.Schema = cfg.Schema.Without(mediaQualityKey)
	}

	return &cfg
}

func RepaintIfRecolored(before, after config.Settings) tea.Cmd {
	if before.SyntaxTheme != after.SyntaxTheme {
		return tea.ClearScreen
	}

	return nil
}

func (m *Window) ApplySettings(s config.Settings) {
	m.Cfg.Settings = s
	media.SetQuality(s.MediaQuality)
	theme.Apply(m.Cfg.Theme)

	for _, e := range m.Docs.Tabs.Documents() {
		e.ApplySettings(m.Cfg.ResolvedSettings())
	}

	m.Tree.Update(explorer.Refresh{})
	m.Resize()
	m.saveSettings(s)
}

func (m *Window) ApplyKeymap(k config.Keymap) {
	m.Cfg.Keymap = k

	for _, e := range m.Docs.Tabs.Documents() {
		e.SetKeymap(k.Editor)
	}

	m.Tree.Update(explorer.Refresh{})

	if m.Cfg.Dir == "" {
		return
	}

	if err := config.SaveKeymap(m.Cfg.Dir, k); err != nil {
		m.Status = "keybindings not saved: " + err.Error()
	}
}

func (m *Window) saveSettings(s config.Settings) {
	if m.Cfg.Dir == "" {
		return
	}

	if err := config.SaveSettings(m.Cfg.Dir, s); err != nil {
		m.Status = "settings not saved: " + err.Error()
	}
}

func (m *Window) withSettings(screen string) string {
	if m.Settings == nil {
		return screen
	}

	return m.Settings.Overlay(screen)
}

func (m *Window) UpdateSettings(msg tea.Msg) tea.Cmd {
	var cmd tea.Cmd

	for _, event := range m.Settings.Update(msg).Msgs {
		switch event := event.(type) {
		case settings.Applied:
			before := m.Cfg.Settings
			m.ApplyKeymap(event.Keymap)
			m.ApplySettings(event.Settings)
			cmd = RepaintIfRecolored(before, m.Cfg.Settings)
		case settings.Closed:
			m.Settings = nil
		}
	}

	return cmd
}
