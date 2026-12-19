package routing

import (
	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"tie/config"
	"tie/internal/app/internal/documents"
	"tie/internal/app/internal/window"
	"tie/internal/core/git"
	"tie/internal/core/lsp/project"
	"tie/internal/core/search"
	"tie/internal/core/update"
	"tie/internal/core/watch"
	"tie/internal/feature/editor/highlighting"
	"tie/internal/ui/confirm"
	"tie/internal/ui/media"
)

type Model struct {
	*window.Window
	Session                     *documents.Session
	pendingInstall              project.Server
	pendingUpdate, chosenUpdate *update.AvailableMsg
	installingUpdate            bool
	installing                  *confirm.Dialog
	installingTitle             string
	updateSpinner               spinner.Model
	explorerTarget              string
	applyPrompt                 func(string) tea.Cmd
}

func New(root string, clip window.Clipboard, cfg *config.Config) *Model {
	w := window.New(root, clip, cfg)

	return &Model{Window: w, Session: documents.New(w)}
}

func (m *Model) Init() tea.Cmd {
	m.StartPointer()
	media.InitIcons(m.Cfg.Icons)
	return tea.Batch(m.Session.Start(), m.CheckForUpdate())
}

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if _, ok := msg.(media.FrameShown); ok {
		return m, nil
	}

	cmd := tea.Batch(m.update(msg), m.Docs.ShowActiveViewer())
	m.Docs.Tabs.PinEdited()
	m.Docs.Assist.Sync(m.Docs.Tabs.Documents())
	m.Session.FollowActiveTab()
	m.Session.Watch()
	m.offerUpdate()

	return m, tea.Batch(cmd, m.Session.HighlightActive())
}

func (m *Model) update(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.W, m.H = msg.Width, msg.Height
		m.Resize()

		if m.Confirm != nil {
			m.Confirm.Place(m.W, m.H)
		}
	case tea.KeyMsg:
		return m.key(msg)
	case tea.MouseMsg:
		return m.mouse(msg)
	}

	return m.updateBackground(msg)
}

func (m *Model) updateBackground(msg tea.Msg) tea.Cmd {
	if m.Toast.Update(msg) || highlighting.Highlighted(msg) {
		return nil
	}

	if cmd, handled := m.Docs.UpdateMedia(msg); handled {
		return cmd
	}

	return m.updateProject(msg)
}

func (m *Model) updateProject(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case git.StatusMsg:
		m.Session.GotGitStatus(msg)
	case git.LinesMsg:
		m.Session.GotGitLines(msg)
	case spinner.TickMsg:
		return m.spinUpdate(msg)
	case watch.ChangedMsg:
		return m.Session.Changed()
	case tea.FocusMsg:
		return m.Session.RefreshGit()
	case git.DiffMsg:
		m.Session.GotDiff(msg)
	case search.FoundMsg:
		m.showFound(msg)
	case update.AvailableMsg, update.InstalledMsg, update.FailedMsg:
		m.gotUpdate(msg)
	default:
		return m.updateLSP(msg)
	}

	return nil
}

func (m *Model) Close() {
	media.Screen().WriteString(ansi.SetPointerShape("default"))
	m.Session.Close()
}

func (m *Model) OpenOnStart(path string) { m.Session.OpenOnStart(path) }
