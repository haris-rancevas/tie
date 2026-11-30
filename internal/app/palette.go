package app

import (
	"maps"
	"path/filepath"
	"slices"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"ide/internal/buffer"
	"ide/internal/langserver"
	"ide/internal/palette"
	"ide/internal/settings"
	"ide/internal/ui"
)

const (
	maxRecentFiles = 10
	settingHint    = "setting"
	paletteMargin  = 4
	paletteWidth   = 80
	paletteHeight  = 18
)

var commandNames []string

func init() { commandNames = slices.Sorted(maps.Keys(commands)) }

func (m *Model) openPalette(prefix string) tea.Cmd {
	m.clearHover()
	m.palette = palette.New(palette.Sources{
		Files:    palette.ProjectFiles(m.tree.Root, m.skipInPalette),
		Recent:   m.recent,
		Commands: m.paletteCommands(),
		Buffers:  m.openBuffers(),
	}, prefix)
	if e := m.activeEditor(); e != nil {
		return m.lsp.Symbols(e)
	}
	return nil
}

func (m *Model) paletteButtonMouse(msg tea.MouseMsg) tea.Cmd {
	m.paletteButtonHover = true
	if ui.IsLeftClick(msg) {
		return m.openPalette("")
	}
	return nil
}

func (m *Model) skipInPalette(name, path string) bool {
	return name == ".git" || strings.HasPrefix(name, ".") && !m.cfg.Settings.ShowHiddenFiles || m.lastIgnored[path] && !m.cfg.Settings.ShowIgnored
}

func (m *Model) paletteCommands() []palette.Entry {
	var entries []palette.Entry
	add := func(label, action string) {
		if !slices.ContainsFunc(entries, func(e palette.Entry) bool { return e.Action == action }) {
			entries = append(entries, palette.Entry{Label: label, Action: action})
		}
	}
	for _, menu := range m.cfg.Menus.MenuBar {
		for _, item := range menu.Items {
			if !item.IsSeparator() {
				add(item.Label, item.Action)
			}
		}
	}
	for _, action := range commandNames {
		add(ui.ActionLabel(action), action)
	}
	for _, option := range settings.New(m.cfg, m.settingChoiceSets()).Options() {
		entries = append(entries, palette.Entry{Label: option.Label, Hint: settingHint, Setting: option.Key, Value: option.Value})
	}
	return entries
}

func (m *Model) openBuffers() []string {
	buffers := make([]string, len(m.tabs.Editors))
	for i, e := range m.tabs.Editors {
		buffers[i] = m.rel(e.Path)
	}
	return buffers
}

func (m *Model) rememberRecent(path string) {
	relative := m.rel(path)
	m.recent = slices.DeleteFunc(m.recent, func(p string) bool { return p == relative })
	m.recent = append([]string{relative}, m.recent...)
	m.recent = m.recent[:min(len(m.recent), maxRecentFiles)]
}

func (m *Model) showSymbols(found *langserver.Symbols) {
	e := m.activeEditor()
	if m.palette == nil || e == nil || e.Path != found.Path {
		return
	}
	entries := make([]palette.Entry, len(found.Items))
	for i, s := range found.Items {
		entries[i] = palette.Entry{Label: s.Name, Hint: s.Kind, Line: s.Position.Line + 1, Col: s.Position.Character}
	}
	m.palette.SetSymbols(entries)
}

func (m *Model) paletteInput(msg tea.Msg) tea.Cmd {
	chosen, done := m.palette.Update(msg)
	if !done {
		return nil
	}
	m.palette = nil
	return m.runPaletteEntry(chosen)
}

func (m *Model) runPaletteEntry(e palette.Entry) tea.Cmd {
	switch {
	case e.Path != "":
		return m.Open(filepath.Join(m.tree.Root, e.Path))
	case e.Action != "":
		return m.runAction(e.Action)
	case e.Buffer != "":
		return m.Open(filepath.Join(m.tree.Root, e.Buffer))
	case e.Setting != "":
		m.applySettings(settings.New(m.cfg, m.settingChoiceSets()).With(e.Setting, e.Value))
	case e.Line > 0:
		m.goTo(e.Line, e.Col)
	}
	return nil
}

func (m *Model) goTo(line, utf16Col int) {
	if e := m.activeEditor(); e != nil {
		row := line - 1
		e.GoTo(buffer.Pos{Row: row, Col: e.Buf.RuneCol(row, utf16Col)})
		m.setFocus(focusEditor)
	}
}

func (m *Model) placePalette(screen string) string {
	width := min(paletteWidth, m.w-paletteMargin)
	x, y := (m.w-width)/2, menuBarHeight
	m.palette.SetBounds(x, y, width, min(paletteHeight, m.h-menuBarHeight-footerGap-1))
	return ui.Overlay(screen, m.palette.View(), x, y)
}
