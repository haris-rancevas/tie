package routing

import (
	"path/filepath"

	tea "github.com/charmbracelet/bubbletea"

	"tie/internal/core/search"
	"tie/internal/feature/assist"
	"tie/internal/feature/palette"
	"tie/internal/feature/settings"
)

const (
	settingHint = "setting"
)

func (m *Model) openPalette(prefix string) tea.Cmd {
	return m.OpenPaletteIn(prefix, m.Root)
}

func (m *Model) OpenPaletteIn(prefix, searchFolder string) tea.Cmd {
	m.ClearHover()
	m.Palette = palette.New(palette.Sources{Root: m.Root, Folder: searchFolder,
		Files:       search.ProjectFiles(m.Root, m.Session.SkipInPalette),
		Recent:      m.Docs.Recent(),
		Commands:    m.PaletteCommands(),
		Buffers:     m.openBuffers(),
		SearchScope: m.folderName(searchFolder),
	}, prefix)

	if e := m.Docs.Current(); e != nil {
		return m.Docs.Assist.Symbols(e)
	}

	return nil
}

func (m *Model) folderName(folder string) string {
	if folder == m.Root {
		return filepath.Base(folder) + "/"
	}

	return m.Docs.Rel(folder) + "/"
}

func (m *Model) showFound(found search.FoundMsg) {
	if m.Palette != nil {
		m.Palette.Update(found)
	}
}

func (m *Model) PaletteCommands() []palette.Entry {
	toggles := m.menuToggles()
	var entries []palette.Entry

	for _, item := range m.Cfg.Menus.Palette {
		checked, toggle := toggles[item.Action]
		entries = append(entries, palette.Entry{Label: item.Label, Action: item.Action, Toggle: toggle, Checked: checked})
	}

	for _, option := range settings.Options(m.SupportedSettingsConfig()) {
		entries = append(entries, palette.Entry{Label: option.Label, Hint: settingHint, Setting: option.Key, Value: option.Value, Toggle: option.Toggle, Checked: option.On})
	}

	return entries
}

func (m *Model) openBuffers() []string {
	buffers := make([]string, len(m.Docs.Tabs.Documents()))

	for i, e := range m.Docs.Tabs.Documents() {
		buffers[i] = m.Docs.Rel(e.Path)
	}

	return buffers
}

func (m *Model) showSymbols(found *assist.Symbols) {
	e := m.Docs.Current()

	if m.Palette == nil || e == nil || e.Path != found.Path {
		return
	}

	entries := make([]palette.Entry, len(found.Items))

	for i, s := range found.Items {
		entries[i] = palette.Entry{Label: s.Name, Hint: s.Kind, Line: s.Position.Line + 1, Col: s.Position.Character}
	}

	m.Palette.SetSymbols(entries)
}
