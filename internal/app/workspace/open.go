package workspace

import (
	tea "github.com/charmbracelet/bubbletea"

	"tie/internal/core/files"
	"tie/internal/feature/editor"
	"tie/internal/feature/editor/highlighting"
	"tie/internal/ui/media"
)

func (w *Workspace) Open(path string, preview bool) (tea.Cmd, bool, error) {
	if w.Tabs.Select(path, preview) {
		w.rememberRecent(path)

		return nil, false, nil
	}

	loaded, err := w.load(path, preview)

	if err != nil {
		return nil, false, err
	}

	w.rememberRecent(path)

	return tea.Batch(w.Assist.Opened(w.Current()), loaded), true, nil
}

func (w *Workspace) OpenReadOnly(name, content string) {
	e := editor.New(name, content, w.cfg.ResolvedSettings(), w.cfg.Keymap.Editor)
	e.Buf.ReadOnly = true
	w.addTab(e, false)
}

func (w *Workspace) load(path string, preview bool) (tea.Cmd, error) {
	if media.IsMedia(path) {
		return w.openMedia(path, preview), nil
	}

	if !highlighting.IsTextFormat(path, w.cfg.Languages.PlainText) {
		w.openViewer(path, media.Unsupported(path), preview)

		return nil, nil
	}

	data, binary, err := files.ReadText(path, w.cfg.Settings.MaxFileBytes)

	if err != nil {
		return nil, err
	}

	if binary {
		w.openViewer(path, media.Unsupported(path), preview)

		return nil, nil
	}

	e := editor.New(path, string(data), w.cfg.ResolvedSettings(), w.cfg.Keymap.Editor)
	w.Previews.Opened(e)
	w.addTab(e, preview)

	return nil, nil
}
