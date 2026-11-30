package preview

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"ide/internal/editor"
	"ide/internal/theme"
	"ide/internal/ui"
)

const (
	codeLabel   = "Code"
	switchLabel = "Preview"
	labelGap    = "  "
)

type Set struct {
	panes      map[*editor.Model]*Pane
	switchSpan ui.Span
}

func NewSet() *Set { return &Set{panes: map[*editor.Model]*Pane{}} }

func (s *Set) For(e *editor.Model) *Pane {
	if e == nil {
		return nil
	}
	return s.panes[e]
}

func (s *Set) Opened(e *editor.Model) {
	if Supports(e.Path) {
		s.panes[e] = &Pane{}
	}
}

func (s *Set) Forget(e *editor.Model) { delete(s.panes, e) }

func (s *Set) Toggle(e *editor.Model) {
	switch {
	case !Supports(e.Path):
	case s.panes[e] != nil:
		delete(s.panes, e)
	default:
		s.panes[e] = &Pane{}
	}
}

func (s *Set) Switch(e *editor.Model, right int, trailing string) string {
	s.switchSpan = ui.Span{}
	if e == nil || !Supports(e.Path) {
		return ""
	}
	code, rendered := theme.TabActive, theme.Tab
	if s.For(e) != nil {
		code, rendered = theme.Tab, theme.TabActive
	}
	switcher := code.Render(codeLabel) + labelGap + rendered.Render(switchLabel) + trailing
	s.switchSpan = ui.Span{Start: right - lipgloss.Width(switcher), End: right}
	return switcher
}

func (s *Set) SwitchMouse(msg tea.MouseMsg, e *editor.Model) bool {
	if s.switchSpan.Width() == 0 || !s.switchSpan.Contains(msg.X) {
		return false
	}
	if ui.IsLeftClick(msg) {
		previewStart := s.switchSpan.Start + lipgloss.Width(codeLabel+labelGap)
		if wantPreview := msg.X >= previewStart; wantPreview != (s.For(e) != nil) {
			s.Toggle(e)
		}
	}
	return true
}
