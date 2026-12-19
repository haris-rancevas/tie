package documents

import (
	"maps"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"tie/internal/app/internal/window"
	"tie/internal/core/git"
	"tie/internal/feature/editor"
	"tie/internal/feature/explorer"
)

const diffSuffix = ".diff"

func refreshGitLines(e *editor.Model) tea.Cmd {
	if e == nil || e.Buf.ReadOnly {
		return nil
	}

	return git.LinesCmd(e.Path)
}

func (m *Session) RefreshGit() tea.Cmd {
	return tea.Batch(git.StatusCmd(m.win.Root), refreshGitLines(m.win.Docs.Current()))
}

func (m *Session) GotGitStatus(msg git.StatusMsg) {
	m.win.GitBranch = msg.Branch
	m.win.GitAhead, m.win.GitBehind, m.win.GitChanged = msg.Ahead, msg.Behind, len(msg.Statuses)

	if !maps.Equal(msg.Ignored, m.lastIgnored) {
		m.lastIgnored = msg.Ignored
		m.win.Tree.Update(explorer.Ignored(msg.Ignored))
	}

	if msg.Err == nil {
		m.win.Tree.Update(explorer.GitStatuses(msg.Statuses))
	}
}

func (m *Session) GotGitLines(msg git.LinesMsg) {
	for _, e := range m.win.Docs.Tabs.Documents() {
		if e.Path == msg.Path {
			e.SetGitLines(msg.Lines)
		}
	}
}

func (m *Session) ShowDiff(e *editor.Model) tea.Cmd { return git.DiffCmd(e.Path) }

func (m *Session) GotDiff(msg git.DiffMsg) {
	if msg.Err != nil {
		m.win.Status = msg.Err.Error()

		return
	}

	m.openReadOnly(msg.Path+diffSuffix, msg.Text)
}

func (m *Session) openReadOnly(name, content string) {
	m.closeTabNamed(name)
	m.win.Docs.OpenReadOnly(name, content)
	m.win.Resize()
	m.win.SetFocus(window.FocusEditor)
}

func (m *Session) closeTabNamed(name string) {
	if i, open := m.win.Docs.Tabs.Find(name); open {
		m.closeTab(i)
	}
}

func (m *Session) SkipInPalette(name, path string) bool {
	if strings.HasPrefix(name, ".") {
		return name == ".git" || !m.win.Cfg.Settings.ShowHiddenFiles
	}

	return m.lastIgnored[path] && !m.win.Cfg.Settings.ShowIgnored
}
