package app

import (
	"strings"

	"github.com/alecthomas/chroma/v2/styles"
	tea "github.com/charmbracelet/bubbletea"

	"tie/config"
	"tie/internal/feature/editor"
	"tie/internal/feature/explorer"
	"tie/internal/feature/settings"
	"tie/internal/ui/media"
	"tie/internal/ui/theme"
)

func (m *Model) openSettings() tea.Cmd {
	if m.settings != nil {
		m.settings = nil

		return nil
	}

	m.clearHover()
	m.settings = settings.New(m.supportedSettingsConfig(), m.settingChoiceSets())
	m.settings.SetPreview(m.codePreview)
	m.settings.SetVersion(m.version)
	m.setFocus(focusTree)

	return nil
}

func (m *Model) codePreview(width int) string {
	sample := config.PreviewSample()
	e := editor.New(config.PreviewSampleName, sample, m.cfg.Resolve(m.settings.Settings()), nil)
	e.SetSize(width, strings.Count(sample, "\n"))

	return e.View(false)
}

const mediaQualityKey = "mediaQuality"

func (m *Model) supportedSettingsConfig() *config.Config {
	cfg := *m.cfg

	if !m.mediaFiles {
		cfg.Schema = cfg.Schema.Without(mediaQualityKey)
	}

	return &cfg
}

func (m *Model) settingChoiceSets() map[string][]string {
	return map[string][]string{
		"syntaxThemes": append([]string{autoSyntaxTheme}, styles.Names()...),
	}
}

const autoSyntaxTheme = "auto"

func (m *Model) updateSettings(msg tea.Msg) tea.Cmd {
	var cmd tea.Cmd

	if m.settings.Update(msg) && !m.settings.Choosing() {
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
	if before.SyntaxTheme != after.SyntaxTheme {
		return tea.ClearScreen
	}

	return nil
}

func (m *Model) applySettings(s config.Settings) {
	m.cfg.Settings = s
	media.SetQuality(s.MediaQuality)
	theme.Apply(m.cfg.Theme)

	for _, e := range m.tabs.Editors {
		e.ApplySettings(m.cfg.ResolvedSettings())
	}

	m.tree.Update(explorer.Refresh{})
	m.resize()
	m.saveSettings(s)
}

func (m *Model) applyKeymap(k config.Keymap) {
	m.cfg.Keymap = k

	for _, e := range m.tabs.Editors {
		e.SetKeymap(k.Editor)
	}

	m.tree.Update(explorer.Refresh{})

	if m.cfg.Dir == "" {
		return
	}

	if err := config.SaveKeymap(m.cfg.Dir, m.cfg.Init.KeymapToSave(k)); err != nil {
		m.status = "keybindings not saved: " + err.Error()
	}
}

func (m *Model) saveSettings(s config.Settings) {
	if m.cfg.Dir == "" {
		return
	}

	if err := config.SaveSettings(m.cfg.Dir, m.cfg.Init.SettingsToSave(s)); err != nil {
		m.status = "settings not saved: " + err.Error()
	}
}
