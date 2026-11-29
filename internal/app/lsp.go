package app

import (
	"fmt"
	"os/exec"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"ide/internal/buffer"
	"ide/internal/editor"
	"ide/internal/lsp"
)

const hoverDelay = 400 * time.Millisecond

// lspState tracks language servers and what each has been told.
// Only Update touches it; clients are called from commands but are concurrency-safe.
type lspState struct {
	clients  map[string]*lsp.Client // by server ID
	starting map[string]bool
	failed   map[string]bool
	synced   map[*editor.Model]int // buffer version last sent; absent = not opened
	diags    map[string][]lsp.Diagnostic
}

func newLSPState() lspState {
	return lspState{map[string]*lsp.Client{}, map[string]bool{}, map[string]bool{}, map[*editor.Model]int{}, map[string][]lsp.Diagnostic{}}
}

type hoverState struct {
	seq   int // bumps on every pointer move; stale replies are dropped
	path  string
	pos   buffer.Pos
	x, y  int // screen cell the popup anchors to
	popup string
}

type (
	lspStartedMsg struct {
		id     string
		client *lsp.Client
		err    error
	}
	diagMsg struct {
		client *lsp.Client
		d      lsp.Diagnostics
	}
	hoverTickMsg struct{ seq int }
	hoverMsg     struct {
		seq  int
		text string
	}
	defMsg struct {
		locs []lsp.Location
		err  error
	}
)

func (m *Model) client(e *editor.Model) *lsp.Client {
	if srv, ok := lsp.ForPath(e.Path); ok {
		return m.lsp.clients[srv.ID]
	}
	return nil
}

// ensureLSP opens e with its language server, starting the server if needed.
func (m *Model) ensureLSP(e *editor.Model) tea.Cmd {
	srv, ok := lsp.ForPath(e.Path)
	if !ok {
		return nil
	}
	if c := m.lsp.clients[srv.ID]; c != nil {
		m.didOpen(c, srv, e)
		return nil
	}
	if m.lsp.starting[srv.ID] || m.lsp.failed[srv.ID] {
		return nil
	}
	if _, err := exec.LookPath(srv.Cmd[0]); err != nil {
		m.lsp.failed[srv.ID] = true // not installed: stay quiet, syntax colors still work
		return nil
	}
	m.lsp.starting[srv.ID] = true
	root := m.tree.Root
	return func() tea.Msg {
		c, err := lsp.Start(root, srv.Cmd)
		return lspStartedMsg{srv.ID, c, err}
	}
}

func (m *Model) didOpen(c *lsp.Client, srv lsp.Server, e *editor.Model) {
	if _, open := m.lsp.synced[e]; open {
		return
	}
	c.DidOpen(e.Path, srv.Lang, e.Buf.String())
	m.lsp.synced[e] = e.Buf.Version
}

func (m *Model) lspStarted(msg lspStartedMsg) tea.Cmd {
	delete(m.lsp.starting, msg.id)
	if msg.err != nil {
		m.lsp.failed[msg.id] = true
		m.status = msg.err.Error()
		return nil
	}
	m.lsp.clients[msg.id] = msg.client
	for _, e := range m.tabs {
		if srv, ok := lsp.ForPath(e.Path); ok && srv.ID == msg.id {
			m.didOpen(msg.client, srv, e)
		}
	}
	return listen(msg.client)
}

func listen(c *lsp.Client) tea.Cmd {
	return func() tea.Msg { return diagMsg{c, <-c.Events} }
}

func (m *Model) gotDiags(msg diagMsg) tea.Cmd {
	m.lsp.diags[msg.d.Path] = msg.d.Items
	for _, e := range m.tabs {
		if e.Path == msg.d.Path {
			applyDiags(e, msg.d.Items)
		}
	}
	return listen(msg.client)
}

// applyDiags converts LSP ranges (UTF-16) to the editor's rune columns.
func applyDiags(e *editor.Model, items []lsp.Diagnostic) {
	e.Diags = e.Diags[:0]
	for _, d := range items {
		row := d.Range.Start.Line
		if row < 0 || row >= len(e.Buf.Lines) {
			continue
		}
		end := len(e.Buf.Lines[row])
		if d.Range.End.Line == row {
			end = e.Buf.RuneCol(row, d.Range.End.Character)
		}
		sev := editor.Severity(d.Severity)
		if sev == 0 {
			sev = editor.SevError
		}
		e.Diags = append(e.Diags, editor.Diag{Row: row, Start: e.Buf.RuneCol(row, d.Range.Start.Character), End: end, Severity: sev, Message: d.Message})
	}
}

// syncDocs sends edits made since the last sync (full-text sync).
// shortcut: sends the whole file per change; switch to incremental sync if big files lag.
func (m *Model) syncDocs() {
	for _, e := range m.tabs {
		v, open := m.lsp.synced[e]
		if c := m.client(e); c != nil && open && v != e.Buf.Version {
			c.DidChange(e.Path, e.Buf.Version+1, e.Buf.String())
			m.lsp.synced[e] = e.Buf.Version
		}
	}
}

func (m *Model) forget(e *editor.Model) {
	if c := m.client(e); c != nil {
		if _, open := m.lsp.synced[e]; open {
			c.DidClose(e.Path)
		}
	}
	delete(m.lsp.synced, e)
}

func lspPos(e *editor.Model, p buffer.Pos) lsp.Position {
	return lsp.Position{Line: p.Row, Character: e.Buf.UTF16Col(p)}
}

// --- hover ---

func (m *Model) clearHover() {
	m.hover.seq++
	m.hover.popup = ""
}

// hoverAt schedules a hover request for p after the pointer rests there.
func (m *Model) hoverAt(e *editor.Model, p buffer.Pos, x, y int) tea.Cmd {
	if m.hover.popup != "" && m.hover.pos == p && m.hover.path == e.Path {
		return nil
	}
	m.clearHover()
	m.hover.path, m.hover.pos, m.hover.x, m.hover.y = e.Path, p, x, y
	seq := m.hover.seq
	return tea.Tick(hoverDelay, func(time.Time) tea.Msg { return hoverTickMsg{seq} })
}

func (m *Model) requestHover() tea.Cmd {
	e := m.ed()
	if e == nil || e.Path != m.hover.path {
		return nil
	}
	c := m.client(e)
	if c == nil {
		return nil
	}
	seq, path, pos := m.hover.seq, e.Path, lspPos(e, m.hover.pos)
	return func() tea.Msg {
		text, _ := c.Hover(path, pos)
		return hoverMsg{seq, text}
	}
}

func (m *Model) gotHover(msg hoverMsg) {
	if msg.seq == m.hover.seq && msg.text != "" {
		m.hover.popup = m.renderPopup(msg.text)
	}
}

// hoverCursor shows hover info for the text cursor (keyboard).
func (m *Model) hoverCursor() tea.Cmd {
	e := m.ed()
	x, y := e.CursorScreen()
	m.hoverAt(e, e.Buf.Cursor, editorX+x, y+1)
	return m.requestHover()
}

// --- go to definition ---

func (m *Model) definition(e *editor.Model, p buffer.Pos) tea.Cmd {
	c := m.client(e)
	if c == nil {
		m.status = "no language server for this file"
		return nil
	}
	path, pos := e.Path, lspPos(e, p)
	return func() tea.Msg {
		locs, err := c.Definition(path, pos)
		return defMsg{locs, err}
	}
}

func (m *Model) gotDefinition(msg defMsg) tea.Cmd {
	if msg.err != nil || len(msg.locs) == 0 {
		m.status = fmt.Sprint("no definition found ", errText(msg.err))
		return nil
	}
	loc := msg.locs[0]
	cmd := m.Open(loc.Path())
	if e := m.ed(); e != nil && e.Path == loc.Path() {
		row := loc.Range.Start.Line
		e.GoTo(buffer.Pos{Row: row, Col: e.Buf.RuneCol(row, loc.Range.Start.Character)})
	}
	return cmd
}

func errText(err error) string {
	if err == nil {
		return ""
	}
	return "(" + err.Error() + ")"
}

// Close shuts down language servers.
func (m *Model) Close() {
	for _, c := range m.lsp.clients {
		c.Close()
	}
}
