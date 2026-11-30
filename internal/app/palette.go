package app

import (
	"ide/internal/ui"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"ide/internal/buffer"
	"ide/internal/palette"
)

const maxPaletteFiles = 20000

func (m *Model) openPalette(prefix string) tea.Cmd {
	m.clearHover()
	m.palette = palette.New(palette.Sources{Files: m.projectFiles(), Commands: m.paletteCommands(), Buffers: m.openBuffers()}, prefix)
	return nil
}

func (m *Model) paletteButtonMouse(msg tea.MouseMsg) tea.Cmd {
	m.paletteButtonHover = true
	if ui.IsLeftClick(msg) {
		return m.openPalette("")
	}
	return nil
}

func (m *Model) projectFiles() []string {
	var found []string
	filepath.WalkDir(m.tree.Root, func(path string, entry fs.DirEntry, err error) error {
		switch {
		case err != nil || len(found) >= maxPaletteFiles:
			return fs.SkipDir
		case path != m.tree.Root && m.skipInPalette(entry.Name(), path):
			return skip(entry)
		case !entry.IsDir():
			found = append(found, m.rel(path))
		}
		return nil
	})
	return found
}

func (m *Model) skipInPalette(name, path string) bool {
	return name == ".git" || strings.HasPrefix(name, ".") && !m.cfg.Settings.ShowHiddenFiles || m.lastIgnored[path] && !m.cfg.Settings.ShowIgnored
}

func skip(entry fs.DirEntry) error {
	if entry.IsDir() {
		return fs.SkipDir
	}
	return nil
}

func (m *Model) paletteCommands() []palette.Entry {
	var commands []palette.Entry
	for _, menu := range m.cfg.Menus.MenuBar {
		for _, item := range menu.Items {
			isNew := !slices.ContainsFunc(commands, func(e palette.Entry) bool { return e.Action == item.Action })
			if !item.IsSeparator() && isNew {
				commands = append(commands, palette.Entry{Label: item.Label, Action: item.Action})
			}
		}
	}
	return commands
}

func (m *Model) openBuffers() []string {
	buffers := make([]string, len(m.tabs.Editors))
	for i, e := range m.tabs.Editors {
		buffers[i] = m.rel(e.Path)
	}
	return buffers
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
	case e.Line > 0:
		m.goToLine(e.Line)
	}
	return nil
}

func (m *Model) goToLine(line int) {
	if e := m.activeEditor(); e != nil {
		e.GoTo(buffer.Pos{Row: line - 1})
		m.setFocus(focusEditor)
	}
}

func (m *Model) placePalette(screen string) string {
	width := min(80, m.w-4)
	x, y := (m.w-width)/2, menuBarHeight
	m.palette.SetBounds(x, y, width, min(18, m.h-3))
	return ui.Overlay(screen, m.palette.View(), x, y)
}
