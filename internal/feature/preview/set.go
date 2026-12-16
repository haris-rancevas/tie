package preview

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"tie/internal/feature/editor"
	"tie/internal/ui"
	"tie/internal/ui/icons"
)

const (
	buttonGap    = " "
	switchMargin = 2
)

type Set struct {
	panes       map[*editor.Model]*Pane
	switchSpan  ui.Span
	switchHover int
}

const noHover = -1

func NewSet() *Set { return &Set{panes: map[*editor.Model]*Pane{}, switchHover: noHover} }

func (s *Set) For(e *editor.Model) *Pane {
	if e == nil {
		return nil
	}

	return s.panes[e]
}

func (s *Set) Forget(e *editor.Model) {
	if pane := s.panes[e]; pane != nil {
		releaseImages(pane.doc.Images, e.Path)
	}

	delete(s.panes, e)
}

func (s *Set) Toggle(e *editor.Model) {
	switch {
	case !Supports(e.Path):
	case s.panes[e] != nil:
		delete(s.panes, e)
	default:
		s.panes[e] = &Pane{}
	}
}

func (s *Set) Switch(e *editor.Model, right int) string {
	s.switchSpan = ui.Span{}

	if e == nil || !Supports(e.Path) {
		return ""
	}

	previewing := s.For(e) != nil
	switcher := icons.ViewSwitch(false, s.switchState(false, previewing)) + buttonGap + icons.ViewSwitch(true, s.switchState(true, previewing))
	s.switchSpan = ui.Span{Start: right - lipgloss.Width(switcher), End: right}

	return switcher
}

func (s *Set) onPreviewButton(x int) bool {
	return x >= s.switchSpan.Start+lipgloss.Width(icons.ViewSwitch(false, icons.ButtonIdle)+buttonGap)
}

func (s *Set) switchState(preview, previewing bool) icons.ButtonState {
	switch {
	case preview == previewing:
		return icons.ButtonActive
	case s.OnSwitch(s.switchHover) && s.onPreviewButton(s.switchHover) == preview:
		return icons.ButtonHovered
	}

	return icons.ButtonIdle
}

// LeaveSwitch forgets the hovered button once the pointer moves off the switch.
func (s *Set) LeaveSwitch() { s.switchHover = noHover }

func (s *Set) OnSwitch(x int) bool { return s.switchSpan.Width() > 0 && s.switchSpan.Contains(x) }

func (s *Set) SwitchMouse(msg tea.MouseMsg, e *editor.Model) bool {
	if !s.OnSwitch(msg.X) {
		return false
	}

	if ui.IsLeftClick(msg) {
		s.show(e, s.onPreviewButton(msg.X))
	}

	s.switchHover = noHover

	if !ui.IsClick(msg) {
		s.switchHover = msg.X
	}

	return true
}

func (s *Set) show(e *editor.Model, preview bool) {
	if preview != (s.For(e) != nil) {
		s.Toggle(e)
	}
}
