package app

import (
	"fmt"
	"github.com/charmbracelet/bubbles/spinner"
	"os/exec"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"ide/internal/buffer"
	"ide/internal/editor"
	"ide/internal/lsp"
)

type serverStatus int

const (
	serverNotStarted serverStatus = iota
	serverStarting
	serverRunning
	serverUnavailable
)

type languageServer struct {
	status serverStatus
	client *lsp.Client
}

type lspState struct {
	servers map[string]languageServer
	synced  map[*editor.Model]int
	diags   map[string][]lsp.Diagnostic
}

func newLSPState() lspState {
	return lspState{map[string]languageServer{}, map[*editor.Model]int{}, map[string][]lsp.Diagnostic{}}
}

type hoverState struct {
	requestID int
	path      string
	pos       buffer.Pos
	x, y      int
	popup     string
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
	hoverTickMsg struct{ requestID int }
	hoverMsg     struct {
		requestID int
		text      string
		err       error
	}
	defMsg struct {
		locs []lsp.Location
		err  error
	}
)

func (m *Model) client(e *editor.Model) *lsp.Client {
	srv, _ := lsp.ForPath(e.Path)
	return m.lsp.servers[srv.ID].client
}

func (m *Model) ensureLSP(e *editor.Model) tea.Cmd {
	srv, ok := lsp.ForPath(e.Path)
	if !ok {
		return nil
	}
	switch server := m.lsp.servers[srv.ID]; server.status {
	case serverRunning:
		m.didOpen(server.client, srv, e)
	case serverNotStarted:
		return m.startServer(srv)
	}
	return nil
}

func (m *Model) startServer(srv lsp.Server) tea.Cmd {
	if _, err := exec.LookPath(srv.Cmd[0]); err != nil {
		m.lsp.servers[srv.ID] = languageServer{status: serverUnavailable}
		return nil
	}
	m.lsp.servers[srv.ID] = languageServer{status: serverStarting}
	root := m.tree.Root
	return tea.Batch(m.spinner.Tick, func() tea.Msg {
		c, err := lsp.Start(root, srv.Cmd)
		return lspStartedMsg{srv.ID, c, err}
	})
}

func (m *Model) spin(msg spinner.TickMsg) tea.Cmd {
	if !m.anyServerStarting() {
		return nil
	}
	var cmd tea.Cmd
	m.spinner, cmd = m.spinner.Update(msg)
	return cmd
}

func (m *Model) anyServerStarting() bool {
	for _, server := range m.lsp.servers {
		if server.status == serverStarting {
			return true
		}
	}
	return false
}

func (m *Model) didOpen(c *lsp.Client, srv lsp.Server, e *editor.Model) {
	if _, open := m.lsp.synced[e]; open {
		return
	}
	c.DidOpen(e.Path, srv.Lang, e.Buf.String())
	m.lsp.synced[e] = e.Buf.Version
}

func (m *Model) lspStarted(msg lspStartedMsg) tea.Cmd {
	if msg.err != nil {
		m.lsp.servers[msg.id] = languageServer{status: serverUnavailable}
		m.status = msg.err.Error()
		return nil
	}
	m.lsp.servers[msg.id] = languageServer{serverRunning, msg.client}
	m.openTabsOnServer(msg.id, msg.client)
	return listen(msg.client)
}

func (m *Model) openTabsOnServer(id string, c *lsp.Client) {
	for _, e := range m.tabs.Editors {
		if srv, ok := lsp.ForPath(e.Path); ok && srv.ID == id {
			m.didOpen(c, srv, e)
		}
	}
}

func listen(c *lsp.Client) tea.Cmd {
	return func() tea.Msg { return diagMsg{c, <-c.Events} }
}

func (m *Model) gotDiags(msg diagMsg) tea.Cmd {
	m.lsp.diags[msg.d.Path] = msg.d.Items
	for _, e := range m.tabs.Editors {
		if e.Path == msg.d.Path {
			applyDiags(e, msg.d.Items)
		}
	}
	return listen(msg.client)
}

func applyDiags(e *editor.Model, items []lsp.Diagnostic) {
	e.Diags = e.Diags[:0]
	for _, d := range items {
		if d.Range.Start.Line < len(e.Buf.Lines) {
			e.Diags = append(e.Diags, toEditorDiag(e.Buf, d))
		}
	}
}

func toEditorDiag(b *buffer.Buffer, d lsp.Diagnostic) editor.Diag {
	row := d.Range.Start.Line
	return editor.Diag{
		Row:      row,
		Start:    b.RuneCol(row, d.Range.Start.Character),
		End:      b.RuneCol(row, d.Range.EndCharacterOnStartLine()),
		Severity: editor.Severity(max(d.Severity, int(editor.SevError))),
		Message:  d.Message,
	}
}

func (m *Model) syncDocs() {
	for _, e := range m.tabs.Editors {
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

func (m *Model) clearHover() {
	m.hover.requestID++
	m.hover.popup = ""
}

func (m *Model) hoverAt(e *editor.Model, p buffer.Pos, x, y int) tea.Cmd {
	if m.hover.popup != "" && m.hover.pos == p && m.hover.path == e.Path {
		return nil
	}
	m.clearHover()
	m.hover.path, m.hover.pos, m.hover.x, m.hover.y = e.Path, p, x, y
	requestID := m.hover.requestID
	return tea.Tick(m.cfg.Settings.HoverDelay(), func(time.Time) tea.Msg { return hoverTickMsg{requestID} })
}

func (m *Model) requestHover() tea.Cmd {
	e := m.activeEditor()
	if e == nil || e.Path != m.hover.path {
		return nil
	}
	c := m.client(e)
	if c == nil {
		return nil
	}
	requestID, path, pos := m.hover.requestID, e.Path, lspPos(e, m.hover.pos)
	return func() tea.Msg {
		text, err := c.Hover(path, pos)
		return hoverMsg{requestID, text, err}
	}
}

func (m *Model) gotHover(msg hoverMsg) {
	if msg.err != nil {
		m.status = "hover: " + msg.err.Error()
	}
	if msg.requestID == m.hover.requestID && msg.text != "" {
		m.hover.popup = m.renderPopup(msg.text)
	}
}

func (m *Model) hoverCursor() tea.Cmd {
	e := m.activeEditor()
	x, y := e.CursorScreen()
	m.hoverAt(e, e.Buf.Cursor, m.editorX()+x, editorTop+y)
	return m.requestHover()
}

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
	if e := m.activeEditor(); e != nil && e.Path == loc.Path() {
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

func (m *Model) Close() {
	for _, server := range m.lsp.servers {
		if server.status == serverRunning {
			server.client.Close()
		}
	}
}
