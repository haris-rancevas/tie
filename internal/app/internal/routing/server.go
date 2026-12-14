package routing

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"tie/internal/core/lsp/project"
	"tie/internal/feature/assist"
	"tie/internal/feature/editor"
	"tie/internal/ui/confirm"
)

const (
	installQuestion = "%s isn't installed. Install it now?"
	failedQuestion  = "%s couldn't start. Try again?"
)

const (
	restarting    = "Restarting "
	restarted     = "Restarted "
	restartFailed = "Couldn't restart "
)

func (m *Model) offerInstall(srv project.Server) {
	if m.Menu != nil || m.Palette != nil || m.Settings != nil {
		return
	}

	m.pendingInstall = srv
	question := fmt.Sprintf(installQuestion, srv.Cmd[0])
	m.Confirm = confirm.New(question, strings.Join(srv.Install, " "), m.Cfg.Menus.ConfirmInstall)
	m.Confirm.Place(m.W, m.H)
}

func (m *Model) explainServer(e *editor.Model) tea.Cmd {

	if m.Docs.Assist.Running(e) {
		m.offerRestart(e)

		return nil
	}

	if cmd := m.Docs.Assist.Retry(e); cmd != nil {
		return cmd
	}

	srv, _ := project.ForPath(m.Cfg.Languages, e.Path)

	if m.Docs.Assist.Missing(e) {
		m.offerInstall(srv)
	}

	if failure, failed := m.Docs.Assist.Failure(e); failed {
		m.Confirm = confirm.New(fmt.Sprintf(failedQuestion, srv.Cmd[0]), failure, m.Cfg.Menus.ServerFailed)
		m.Confirm.Place(m.W, m.H)

		return nil
	}

	x := m.Panes.Status.Anchor("explainServer")

	return m.Toast.Show(m.Docs.Assist.Name(e), x, m.StatusBarY())
}

func (m *Model) offerRestart(e *editor.Model) {
	x := m.Panes.Status.Anchor("explainServer")
	m.openMenu(assist.RestartItems(m.Cfg.Menus.ServerRunning, m.Docs.Assist.Name(e)), nil, "", x, m.H)
}

func (m *Model) restartServer(e *editor.Model) tea.Cmd {
	return tea.Batch(m.Docs.Assist.Restart(e), m.serverToast(restarting+m.Docs.Assist.Name(e)))
}

func (m *Model) serverToast(text string) tea.Cmd {
	x := m.Panes.Status.Anchor("explainServer")

	return m.Toast.Show(text, x, m.StatusBarY())
}

func (m *Model) installServer() tea.Cmd {
	srv := m.pendingInstall
	m.pendingInstall, m.Status = project.Server{}, ""

	return m.Docs.Assist.Install(srv)
}
