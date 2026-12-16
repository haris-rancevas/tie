package workspace

import (
	tea "github.com/charmbracelet/bubbletea"

	"tie/internal/feature/editor"
	"tie/internal/ui/media"
)

func (w *Workspace) openMedia(path string, preview bool) tea.Cmd {
	viewer, cmd := media.Open(path, media.DefaultRenderer(), w.cfg.Settings.MaxFileBytes)
	w.openViewer(path, viewer, preview)

	return cmd
}

func (w *Workspace) openViewer(path string, viewer *media.Viewer, preview bool) {
	e := editor.New(path, "", w.cfg.ResolvedSettings(), w.cfg.Keymap.Editor)
	e.Buf.ReadOnly = true
	w.viewers[e] = viewer
	w.addTab(e, preview)
}

func (w *Workspace) UpdateMedia(msg tea.Msg) (tea.Cmd, bool) {
	for _, v := range w.viewers {
		if cmd, handled := v.Update(msg); handled {
			return cmd, true
		}
	}

	return nil, false
}

func (w *Workspace) ShowActiveViewer() tea.Cmd {
	var cmds []tea.Cmd

	for e, v := range w.viewers {
		cmds = append(cmds, v.SetVisible(e == w.Current()))
	}

	return tea.Batch(cmds...)
}
