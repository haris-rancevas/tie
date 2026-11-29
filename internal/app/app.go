// Package app is the root Bubble Tea model: layout, tabs, focus, status bar,
// find prompt and file I/O. Components (tree, editor) do the detailed work.
package app

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/glamour"

	"ide/internal/editor"
	"ide/internal/filetree"
)

const (
	sidebarW = 30
	editorX  = sidebarW + 1 // sidebar + border
	maxFile  = 4 << 20
)

type focus int

const (
	focusTree focus = iota
	focusEditor
	focusFind
)

// Clipboard is satisfied by github.com/atotto/clipboard (see cmd/ide).
type Clipboard interface {
	ReadAll() (string, error)
	WriteAll(string) error
}

type span struct{ x0, x1 int } // tab bar hit area, relative to editorX

type Model struct {
	tree    *filetree.Model
	tabs    []*editor.Model
	active  int
	focus   focus
	find    string
	status  string
	confirm string // action that must be repeated to confirm discarding changes
	clip    Clipboard
	w, h    int
	tabHits []span // rebuilt by View; indexes into tabs
	lsp     lspState
	hover   hoverState
	md      *glamour.TermRenderer // created on first popup
}

func New(root string, clip Clipboard) *Model {
	return &Model{tree: filetree.New(root), clip: clip, lsp: newLSPState()}
}

func (m *Model) ed() *editor.Model {
	if len(m.tabs) == 0 {
		return nil
	}
	return m.tabs[m.active]
}

func (m *Model) setFocus(f focus) {
	if f != focusTree && m.ed() == nil {
		f = focusTree
	}
	m.focus = f
}

func (m *Model) resize() {
	m.tree.SetSize(sidebarW, m.h-1)
	for _, t := range m.tabs {
		t.SetSize(m.w-editorX, m.h-2)
	}
}

// Open opens path in a tab (or switches to it); the command starts its language server.
func (m *Model) Open(path string) tea.Cmd {
	for i, t := range m.tabs {
		if t.Path == path {
			m.active = i
			m.setFocus(focusEditor)
			return nil
		}
	}
	if err := m.load(path); err != nil {
		m.status = err.Error()
		return nil
	}
	m.status = ""
	e := m.ed()
	applyDiags(e, m.lsp.diags[path])
	return m.ensureLSP(e)
}

func (m *Model) load(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	if info.Size() > maxFile {
		return fmt.Errorf("%s is too large to open", filepath.Base(path))
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if bytes.IndexByte(data[:min(len(data), 8000)], 0) >= 0 {
		return fmt.Errorf("%s looks binary, not opened", filepath.Base(path))
	}
	m.tabs = append(m.tabs, editor.New(path, string(data)))
	m.active = len(m.tabs) - 1
	m.resize()
	m.setFocus(focusEditor)
	return nil
}

func (m *Model) save() {
	e := m.ed()
	if e == nil {
		return
	}
	if err := os.WriteFile(e.Path, []byte(e.Buf.String()), 0o644); err != nil {
		m.status = "save failed: " + err.Error()
		return
	}
	e.Buf.Dirty = false
	m.status = "saved " + m.rel(e.Path)
}

// guard returns true when the action may proceed: either nothing is lost,
// or the same action was just requested a second time.
func (m *Model) guard(dirty bool, action, pending, msg string) bool {
	if !dirty || pending == action {
		return true
	}
	m.confirm, m.status = action, msg
	return false
}

func (m *Model) closeTab(i int, pending string) {
	if !m.guard(m.tabs[i].Buf.Dirty, "close:"+m.tabs[i].Path, pending, "unsaved changes — close again to discard") {
		return
	}
	m.forget(m.tabs[i])
	m.tabs = append(m.tabs[:i], m.tabs[i+1:]...)
	if m.active >= i {
		m.active = max(0, m.active-1)
	}
	m.setFocus(m.focus)
}

func (m *Model) anyDirty() bool {
	for _, t := range m.tabs {
		if t.Buf.Dirty {
			return true
		}
	}
	return false
}

func (m *Model) rel(p string) string {
	if r, err := filepath.Rel(m.tree.Root, p); err == nil {
		return r
	}
	return p
}

func (m *Model) Init() tea.Cmd { return nil }

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	cmd := m.update(msg)
	m.syncDocs()
	return m, cmd
}

func (m *Model) update(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.w, m.h = msg.Width, msg.Height
		m.resize()
	case tea.KeyMsg:
		return m.key(msg)
	case tea.MouseMsg:
		return m.mouse(msg)
	case lspStartedMsg:
		return m.lspStarted(msg)
	case diagMsg:
		return m.gotDiags(msg)
	case hoverTickMsg:
		if msg.seq == m.hover.seq {
			return m.requestHover()
		}
	case hoverMsg:
		m.gotHover(msg)
	case defMsg:
		return m.gotDefinition(msg)
	}
	return nil
}
