package tabs

import (
	"path/filepath"
	"slices"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"ide/internal/editor"
	"ide/internal/icons"
	"ide/internal/theme"
	"ide/internal/ui"
)

const (
	closeAreaWidth = 4
	none           = -1
	labelPadding   = "  "
)

type Click int

const (
	NoClick Click = iota
	Selected
	CloseRequested
)

type Bar struct {
	Editors    []*editor.Model
	Active     int
	hover      int
	dragged    int
	first      int
	shownFirst int
	spans      []ui.Span
}

func New() *Bar { return &Bar{hover: none, dragged: none, first: none} }

func (b *Bar) Current() *editor.Model {
	if len(b.Editors) == 0 {
		return nil
	}
	return b.Editors[b.Active]
}

func (b *Bar) Add(e *editor.Model) {
	b.Editors = append(b.Editors, e)
	b.Active = len(b.Editors) - 1
}

func (b *Bar) Find(path string) (int, bool) {
	i := slices.IndexFunc(b.Editors, func(e *editor.Model) bool { return e.Path == path })
	return i, i >= 0
}

func (b *Bar) Remove(i int) {
	b.Editors = slices.Delete(b.Editors, i, i+1)
	if b.Active >= i {
		b.Active = max(0, b.Active-1)
	}
}

func (b *Bar) Next() { b.Active = (b.Active + 1) % len(b.Editors) }

func (b *Bar) FollowActive() { b.first = none }

func (b *Bar) Hovered() int { return b.hover }

func (b *Bar) ClearHover() { b.hover = none }

func (b *Bar) Span(i int) ui.Span { return b.spans[i] }

func (b *Bar) Dragging() bool { return b.dragged != none }

func (b *Bar) StopDrag() { b.dragged = none }

func (b *Bar) View(width int) string {
	b.spans = make([]ui.Span, len(b.Editors))
	if len(b.Editors) == 0 {
		return strings.Repeat(" ", max(0, width))
	}
	labels := make([]string, len(b.Editors))
	for i := range b.Editors {
		labels[i] = b.Label(i)
	}
	var bar strings.Builder
	x := 0
	b.shownFirst = b.firstShown(labels, width)
	for i := b.shownFirst; i < len(labels) && x+lipgloss.Width(labels[i]) <= width; i++ {
		w := lipgloss.Width(labels[i])
		b.spans[i] = ui.Span{Start: x, End: x + w}
		bar.WriteString(labels[i])
		x += w
	}
	return bar.String() + strings.Repeat(" ", max(0, width-x))
}

func (b *Bar) Label(i int) string {
	e := b.Editors[i]
	style := b.style(i)
	name := style.Render(" " + filepath.Base(e.Path) + editor.UnsavedMark(e.Buf.Dirty))
	return " " + icons.For(e.Path, false, false).Render(style.GetBackground()) + name + " " + b.closeMark(i) + labelPadding
}

func (b *Bar) style(i int) lipgloss.Style {
	switch i {
	case b.Active:
		return theme.TabActive
	case b.hover:
		return theme.TabHover
	default:
		return theme.Tab
	}
}

func (b *Bar) closeMark(i int) string {
	if i == b.hover {
		return lipgloss.NewStyle().Foreground(theme.ErrorFg).Bold(true).Render(icons.UI().Close)
	}
	return theme.Tab.Render(icons.UI().TabClose)
}

func (b *Bar) firstShown(labels []string, width int) int {
	if b.first == none {
		return firstVisible(labels, b.Active, width)
	}
	return min(b.first, len(labels)-1)
}

func firstVisible(labels []string, active, width int) int {
	first, used := active, lipgloss.Width(labels[active])
	for first > 0 && used+lipgloss.Width(labels[first-1]) <= width {
		first--
		used += lipgloss.Width(labels[first])
	}
	return first
}

func (b *Bar) at(x int) (int, bool) {
	for i, span := range b.spans {
		if span.Contains(x) {
			return i, true
		}
	}
	return none, false
}

func (b *Bar) Mouse(msg tea.MouseMsg, x int) (Click, int) {
	if ui.IsWheel(msg) {
		b.scroll(ui.WheelStep(msg))
		return NoClick, none
	}
	i, onTab := b.at(x)
	b.hover = i
	if !onTab || msg.Action != tea.MouseActionPress {
		return NoClick, none
	}
	switch {
	case msg.Button == tea.MouseButtonMiddle, x >= b.spans[i].End-closeAreaWidth:
		return CloseRequested, i
	case msg.Button == tea.MouseButtonLeft:
		b.Active, b.dragged = i, i
		return Selected, i
	}
	return NoClick, none
}

func (b *Bar) Drag(msg tea.MouseMsg, x int) {
	if msg.Action == tea.MouseActionRelease {
		b.dragged = none
		return
	}
	if target, onTab := b.at(x); onTab && target != b.dragged {
		b.move(b.dragged, target)
	}
}

func (b *Bar) move(from, to int) {
	e := b.Editors[from]
	b.Editors = slices.Insert(slices.Delete(b.Editors, from, from+1), to, e)
	b.Active, b.dragged = to, to
}

func (b *Bar) scroll(step int) {
	if b.first == none {
		b.first = b.shownFirst
	}
	b.first = max(0, min(b.first+step, len(b.Editors)-1))
}
