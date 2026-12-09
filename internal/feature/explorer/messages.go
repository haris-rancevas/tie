package explorer

import (
	tea "github.com/charmbracelet/bubbletea"

	"tie/config"
	"tie/internal/core/git"
	"tie/internal/feature/editor"
)

type (
	OpenFile struct {
		Path    string
		Preview bool
	}

	Created struct{ Path string }
	Deleted struct{ Path string }
	Failed  struct{ Err error }
	Find    struct{ Folder string }
	Moved   struct {
		From, To string
		Replaced bool
	}

	Ask struct {
		Title, Initial string
		Answer         func(name string) tea.Msg
	}

	Menu struct {
		Items      []config.MenuItem
		Target     string
		X, Y       int
		Confirming bool
	}

	Confirm struct {
		Question, Detail string
		Items            []config.MenuItem
	}

	Copy struct {
		Label, Text string
		X, Y        int
	}
)

type (
	Away        tea.MouseMsg
	Run         struct{ Action, Target string }
	Reveal      struct{ Path string }
	Refresh     struct{}
	Problems    map[string]editor.ProblemCount
	GitStatuses map[string]git.FileStatus
	Ignored     map[string]bool
)
