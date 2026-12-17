package documents

import (
	tea "github.com/charmbracelet/bubbletea"

	"tie/internal/app/internal/window"
	"tie/internal/core/git"
	"tie/internal/core/watch"
	"tie/internal/feature/explorer"
	"tie/internal/ui/media"
)

type Session struct {
	win                  *window.Window
	revealed             string
	awaitingConfirmation string
	Launch               func(target string) error
	startup              tea.Cmd
	pendingMedia         string
	AppFor               func(path string) string
	lastIgnored          map[string]bool
	Watcher              *watch.Watcher
	gitDirs              []string
}

func New(w *window.Window) *Session {
	m := &Session{win: w, Launch: launchWithSystem, AppFor: defaultAppName, Watcher: watch.New(), gitDirs: git.WatchDirs(w.Root)}
	m.Watch()

	return m
}

func (m *Session) Watch() { m.Watcher.Watch(append(m.win.Tree.OpenDirs(), m.gitDirs...)) }

func (m *Session) Start() tea.Cmd { return tea.Batch(m.startup, m.RefreshGit(), m.Watcher.Wait()) }

func (m *Session) Changed() tea.Cmd {
	m.win.Tree.Update(explorer.Refresh{})
	m.win.Docs.ReloadChangedFiles()

	return tea.Batch(m.RefreshGit(), m.Watcher.Wait())
}

func (m *Session) FollowActiveTab() {
	e := m.win.Docs.Current()

	if e == nil || e.Path == m.revealed {
		return
	}

	m.revealed = e.Path
	m.win.Docs.Tabs.FollowActive()
	m.win.Tree.Update(explorer.Reveal{Path: e.Path})
}

func (m *Session) HighlightActive() tea.Cmd {
	if e := m.win.Docs.Current(); e != nil {
		return e.Highlight()
	}

	return nil
}

func (m *Session) Close() {
	m.win.Docs.Assist.Close()
	m.Watcher.Close()
	media.Cleanup()
}

func (m *Session) TakeConfirmation() string {
	pending := m.awaitingConfirmation
	m.awaitingConfirmation = ""

	return pending
}
