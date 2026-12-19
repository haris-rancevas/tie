package workspace

import (
	"os"
	"path/filepath"
	"slices"

	"tie/config"
	"tie/internal/core/files"
	"tie/internal/feature/assist"
	"tie/internal/feature/editor"
	"tie/internal/feature/preview"
	"tie/internal/feature/tabs"
	"tie/internal/ui/media"
)

const maxRecentFiles = 10

type Workspace struct {
	root     string
	cfg      *config.Config
	Tabs     *tabs.Model
	Previews *preview.Set
	recent   []string
	viewers  map[*editor.Model]*media.Viewer
	Assist   *assist.Model
}

func (w *Workspace) Current() *editor.Model { return w.Tabs.Current() }

func (w *Workspace) Viewer(e *editor.Model) *media.Viewer { return w.viewers[e] }

func (w *Workspace) addTab(e *editor.Model, preview bool) {
	if !preview {
		w.Tabs.Add(e)

		return
	}

	if replaced := w.Tabs.AddPreview(e); replaced != nil {
		w.forget(replaced)
	}
}

func (w *Workspace) forget(e *editor.Model) {
	w.Assist.Forget(e)
	w.Previews.Forget(e)

	if v := w.viewers[e]; v != nil {
		v.Close()
		delete(w.viewers, e)
		media.Forget(e.Path, media.DefaultRenderer())
	}
}

func (w *Workspace) RetargetTabs(from, to string) {
	for _, e := range w.Tabs.Documents() {
		if moved, ok := files.Moved(e.Path, from, to); ok {
			w.Assist.Forget(e)
			e.Path = moved
		}
	}
}

func (w *Workspace) ReloadChangedFiles() {
	for _, e := range w.Tabs.Documents() {
		if e.Buf.Dirty || w.viewers[e] != nil {
			continue
		}

		onDisk, err := os.ReadFile(e.Path)

		switch {
		case os.IsNotExist(err):
			e.Buf.MarkUnsaved()
		case err == nil && string(onDisk) != e.Buf.String():
			e.Buf.Reload(string(onDisk))
		}
	}
}

func (w *Workspace) rememberRecent(path string) {
	relative := w.Rel(path)
	w.recent = slices.DeleteFunc(w.recent, func(p string) bool { return p == relative })
	w.recent = append([]string{relative}, w.recent...)
	w.recent = w.recent[:min(len(w.recent), maxRecentFiles)]
}

func (w *Workspace) Rel(p string) string {
	if r, err := filepath.Rel(w.root, p); err == nil {
		return r
	}

	return p
}

func New(root string, cfg *config.Config, trailing func() string) *Workspace {
	w := &Workspace{root: root, cfg: cfg, Tabs: tabs.New(cfg, trailing), Previews: preview.NewSet(), viewers: map[*editor.Model]*media.Viewer{}}
	w.Assist = assist.New(root, cfg, w.Current)

	return w
}

func (w *Workspace) CloseTab(index int) {
	w.forget(w.Tabs.Documents()[index])
	w.Tabs.Remove(index)
}

func (w *Workspace) Recent() []string { return slices.Clone(w.recent) }
