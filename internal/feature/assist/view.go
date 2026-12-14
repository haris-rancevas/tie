package assist

import (
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"tie/internal/ui/overlay"

	"tie/internal/feature/assist/internal/completion"
	"tie/internal/feature/editor"
)

func (m *Model) Overlay(screen string) string {
	switch {
	case m.Suggesting():
		return m.placeCompletion(m.placeSignature(screen))
	case m.hasPopup():
		return m.placePopup(screen, m.area.X+m.area.W, m.top, m.bottom)
	}

	return m.placeSignature(screen)
}

func (m *Model) placeSignature(screen string) string {
	e := m.activeEditor()

	if !m.signature.ShowsAt(e) {
		return screen
	}

	width := m.area.X + m.area.W
	box := m.signature.Box(width)
	x, y := e.CursorScreen()
	cursorRow := m.area.Y + y

	return overlay.Draw(screen, box, overlay.FitX(box, m.area.X+x-m.signature.Centre(), width), m.aboveUnlessNoRoom(box, cursorRow))
}

func (m *Model) aboveUnlessNoRoom(box string, row int) int {
	if above := row - lipgloss.Height(box); above >= m.top {
		return above
	}

	return row + 1
}

func (m *Model) GhostText(e *editor.Model) string {
	if m.completion == nil || !m.cfg.Settings.SuggestionPreview {
		return ""
	}

	_, typed := e.WordBeforeCursor()

	return m.completion.Ghost(typed)
}

func (m *Model) placeCompletion(screen string) string {
	x, y := m.activeEditor().CursorScreen()
	labelsUnderTypedWord := m.area.X + x - ansi.StringWidth(m.typedPrefix()) - completion.LabelInset()
	list := m.completion.View()
	docs := m.completionDocs(list, labelsUnderTypedWord)

	return overlay.PlaceWithSide(screen, list, docs, labelsUnderTypedWord, m.area.Y+y, m.area.X+m.area.W, m.top, m.bottom)
}

func (m *Model) completionDocs(list string, listX int) string {
	chosen := m.completion.Chosen()

	if !m.cfg.Settings.SuggestionDocs || m.completionDocsHidden || completion.RowSaysItAll(chosen) {
		return ""
	}

	room := overlay.SideRoom(list, listX, m.area.X+m.area.W)

	return completion.Docs(m.popup.Describe(chosen, room), room)
}
