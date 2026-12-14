package git

import tea "github.com/charmbracelet/bubbletea"

type (
	StatusMsg struct {
		Statuses      map[string]FileStatus
		Ignored       map[string]bool
		Branch        string
		Ahead, Behind int
		Err           error
	}

	LinesMsg struct {
		Path  string
		Lines map[int]LineChange
	}

	DiffMsg struct {
		Path, Text string
		Err        error
	}
)

func StatusCmd(root string) tea.Cmd {
	return func() tea.Msg {
		statuses, err := Statuses(root)
		ahead, behind := AheadBehind(root)

		return StatusMsg{statuses, Ignored(root), Branch(root), ahead, behind, err}
	}
}

func LinesCmd(path string) tea.Cmd {
	return func() tea.Msg {
		lines, _ := LineChanges(path)

		return LinesMsg{path, lines}
	}
}

func DiffCmd(path string) tea.Cmd {
	return func() tea.Msg {
		text, err := Diff(path)

		return DiffMsg{path, text, err}
	}
}
