package app

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"

	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/glamour"

	"ide/config"
	"ide/internal/editor"
	"ide/internal/files"
	"ide/internal/filetree"
	"ide/internal/menu"
	"ide/internal/palette"
	"ide/internal/prompt"
	"ide/internal/settings"
	"ide/internal/statusbar"
	"ide/internal/theme"
)

type focus int

const (
	focusTree focus = iota
	focusEditor
	focusFind
)

type Clipboard interface {
	ReadAll() (string, error)
	WriteAll(string) error
}

type Model struct {
	tree                 *filetree.Model
	tabs                 []*editor.Model
	active               int
	focus                focus
	find                 string
	status               string
	awaitingConfirmation string
	clip                 Clipboard
	w, h                 int
	tabAreas             []tabArea
	tabHover             int
	menuHover            int
	menuTitleAreas       []tabArea
	statusBar            statusbar.Bar
	gitBranch            string
	lastIgnored          map[string]bool
	openMenuTitle        int
	draggedTab           int
	tabFirst             int
	previews             map[*editor.Model]*preview
	previewSwitchArea    tabArea
	tabShownFirst        int
	sidebarDrag          int
	gapHover             bool
	cfg                  *config.Config
	startup              tea.Cmd
	settings             *settings.Panel
	menu                 *menu.Model
	palette              *palette.Model
	prompt               *prompt.Model
	applyPrompt          func(value string) tea.Cmd
	explorerTarget       string
	trashDir             string
	lsp                  lspState
	hover                hoverState
	md                   *glamour.TermRenderer
	spinner              spinner.Model
}

func New(root string, clip Clipboard, cfg *config.Config) *Model {
	m := &Model{tree: filetree.New(root, cfg.Settings.ShowHiddenFiles, cfg.Keymap.Tree), clip: clip, cfg: cfg, lsp: newLSPState(), tabHover: -1, menuHover: -1, draggedTab: -1, tabFirst: -1, previews: map[*editor.Model]*preview{}, sidebarDrag: -1, openMenuTitle: -1, trashDir: files.TrashDir(), spinner: spinner.New(spinner.WithSpinner(spinner.MiniDot))}
	m.tree.ShowIgnored = cfg.Settings.ShowIgnored
	theme.Apply(cfg.ActiveTheme())
	return m
}

const minSidebarWidth = 12

const minEditorWidth = 30

func (m *Model) sidebarWidth() int {
	return max(minSidebarWidth, min(m.cfg.Settings.SidebarWidth, m.w-paneGap-minEditorWidth))
}

const (
	sidebarPadding      = 2
	paneGap             = 3
	headerGap           = 1
	footerGap           = 1
	bodyTop             = menuBarHeight + headerGap
	sidebarHeaderHeight = 2
	treeTop             = bodyTop + sidebarHeaderHeight
	editorTop           = bodyTop
)

func (m *Model) editorX() int { return m.sidebarWidth() + paneGap }

func (m *Model) bodyHeight() int { return m.h - bodyTop - footerGap - 1 }

func (m *Model) activeEditor() *editor.Model {
	if len(m.tabs) == 0 {
		return nil
	}
	return m.tabs[m.active]
}

func (m *Model) setFocus(f focus) {
	if f != focusTree && m.activeEditor() == nil {
		f = focusTree
	}
	m.focus = f
}

func (m *Model) resize() {
	m.tree.SetSize(m.sidebarWidth()-sidebarPadding, m.bodyHeight()-sidebarHeaderHeight)
	for _, t := range m.tabs {
		t.SetSize(m.w-m.editorX(), m.bodyHeight())
	}
}

func (m *Model) Open(path string) tea.Cmd {
	m.settings = nil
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
	e := m.activeEditor()
	applyDiags(e, m.lsp.diags[path])
	return tea.Batch(m.ensureLSP(e), refreshGitLines(e))
}

func (m *Model) load(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	if info.Size() > m.cfg.Settings.MaxFileBytes {
		return fmt.Errorf("%s is too large to open", filepath.Base(path))
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if bytes.IndexByte(data[:min(len(data), 8000)], 0) >= 0 {
		return fmt.Errorf("%s looks binary, not opened", filepath.Base(path))
	}
	m.tabs = append(m.tabs, editor.New(path, string(data), m.cfg.ResolvedSettings(), m.cfg.Keymap.Editor))
	m.active = len(m.tabs) - 1
	m.resize()
	m.setFocus(focusEditor)
	return nil
}

func (m *Model) save(e *editor.Model) tea.Cmd {
	if e.Buf.ReadOnly {
		m.status = "read-only view, nothing to save"
		return nil
	}
	if err := os.WriteFile(e.Path, []byte(e.Buf.String()), 0o644); err != nil {
		m.status = "save failed: " + err.Error()
		return nil
	}
	e.Buf.Dirty = false
	m.status = "saved " + m.rel(e.Path)
	return m.refreshGit()
}

func (m *Model) guard(dirty bool, action, pending, msg string) bool {
	if !dirty || pending == action {
		return true
	}
	m.awaitingConfirmation, m.status = action, msg
	return false
}

func (m *Model) closeTab(i int, pending string) {
	if !m.guard(m.tabs[i].Buf.Dirty, "close:"+m.tabs[i].Path, pending, "unsaved changes — close again to discard") {
		return
	}
	m.forget(m.tabs[i])
	delete(m.previews, m.tabs[i])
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

func (m *Model) OpenOnStart(path string) {
	if path != "" {
		m.startup = m.Open(path)
	}
}

func (m *Model) Init() tea.Cmd {
	return tea.Batch(m.startup, m.refreshGit(), m.scheduleGitRefresh())
}

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	cmd := m.update(msg)
	m.syncDocs()
	m.followActiveTab()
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
	}
	return m.updateBackground(msg)
}

func (m *Model) updateBackground(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case gitStatusMsg:
		m.gotGitStatus(msg)
	case gitLinesMsg:
		m.gotGitLines(msg)
	case gitTickMsg:
		return tea.Batch(m.refreshGit(), m.scheduleGitRefresh())
	case diffMsg:
		m.gotDiff(msg)
	case spinner.TickMsg:
		return m.spin(msg)
	default:
		return m.updateLSP(msg)
	}
	return nil
}

func (m *Model) updateLSP(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case lspStartedMsg:
		return m.lspStarted(msg)
	case diagMsg:
		return m.gotDiags(msg)
	case hoverTickMsg:
		if msg.requestID == m.hover.requestID {
			return m.requestHover()
		}
	case hoverMsg:
		m.gotHover(msg)
	case defMsg:
		return m.gotDefinition(msg)
	}
	return nil
}

func (m *Model) followActiveTab() {
	e := m.activeEditor()
	if e == nil || e.Path == m.tree.Active {
		return
	}
	m.tree.Active, m.tabFirst = e.Path, -1
	m.tree.Reveal(e.Path)
}
