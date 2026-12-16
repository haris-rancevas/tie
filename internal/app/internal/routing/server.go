package routing

import (
	"cmp"
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"tie/config"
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
	addServerQuestion = "No language server for %s files. Add one?"
	addServerDetail   = "tie saves it in %s"
	serverCommandAsk  = "Server command"
	languageIDAsk     = "Language ID"
	plainText         = "plaintext"
	serverNotSaved    = "server not saved: "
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
	if _, ok := project.ForPath(m.Cfg.Languages, e.Path); !ok {
		m.offerServer(e)

		return nil
	}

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
	m.openMenu(assist.RestartItems(m.Cfg.Menus.ServerRunning), nil, "", x, m.H)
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

func (m *Model) offerServer(e *editor.Model) {
	question := fmt.Sprintf(addServerQuestion, fileKind(e.Path))
	detail := fmt.Sprintf(addServerDetail, config.LanguagesPath(m.Cfg.Dir))
	m.Confirm = confirm.New(question, detail, m.Cfg.Menus.AddServer)
	m.Confirm.Place(m.W, m.H)
}

func (m *Model) addServer(e *editor.Model) tea.Cmd {
	current, _ := project.ForPath(m.Cfg.Languages, e.Path)

	m.ask(serverCommandAsk, strings.Join(current.Cmd, " "), func(command string) tea.Cmd {
		argv := strings.Fields(command)

		if len(argv) == 0 {
			return nil
		}

		m.ask(languageIDAsk, cmp.Or(current.Lang, languageID(e)), func(id string) tea.Cmd {
			return m.saveServer(e, argv, cmp.Or(strings.TrimSpace(id), languageID(e)))
		})

		return nil
	})

	return nil
}

func (m *Model) saveServer(e *editor.Model, argv []string, id string) tea.Cmd {
	if current, ok := project.ForPath(m.Cfg.Languages, e.Path); ok && slices.Equal(current.Cmd, argv) && current.Lang == id {
		return nil
	}

	if m.Cfg.Dir != "" {
		if err := config.SaveServer(m.Cfg.Dir, e.Path, argv, id); err != nil {
			m.Status = serverNotSaved + err.Error()

			return nil
		}
	}

	return m.Docs.Assist.Replace(e, m.Docs.Tabs.Documents(), func() { m.Cfg.Languages.AddServer(e.Path, argv, id) })
}

func (m *Model) editLanguages() tea.Cmd {
	if m.Cfg.Dir == "" {
		return nil
	}

	path, err := config.EnsureLanguagesFile(m.Cfg.Dir)

	if err != nil {
		m.Status = err.Error()

		return nil
	}

	return m.Session.Open(path)
}

func fileKind(path string) string { return cmp.Or(filepath.Ext(path), filepath.Base(path)) }

func languageID(e *editor.Model) string {
	if language := strings.ToLower(e.Language()); language != plainText {
		return language
	}

	return strings.ToLower(strings.TrimPrefix(fileKind(e.Path), "."))
}
