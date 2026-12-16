package breadcrumbs

import (
	"path/filepath"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"tie/internal/ui"
	"tie/internal/ui/icons"
	"tie/internal/ui/theme"
)

const (
	none             = -1
	separatorDimming = 0.4
)

// Browse asks for a list of the folder's contents under the separator at X, Y.
type Browse struct {
	Folder string
	X, Y   int
}

// Reveal asks the explorer to show a folder.
type Reveal struct{ Folder string }

type crumb struct {
	span      ui.Span
	text      string
	folder    string
	separator bool
	last      bool
}

type Model struct {
	ui.Placed
	root     string
	current  func() string
	browsing func() bool
	hover    int
	opened   int
	crumbs   []crumb
}

// New takes browsing, which reports whether the list a separator opened is still showing.
func New(root string, current func() string, browsing func() bool) *Model {
	return &Model{root: root, current: current, browsing: browsing, hover: none, opened: none}
}

func (m *Model) layout() {
	m.crumbs = nil
	path := m.current()

	if path == "" {
		return
	}

	rel, err := filepath.Rel(m.root, path)

	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		m.add(crumb{text: filepath.Base(path), last: true})

		return
	}

	folder := m.root
	m.add(crumb{text: filepath.Base(m.root), folder: folder})
	parts := strings.Split(rel, string(filepath.Separator))

	for i, part := range parts {
		m.add(crumb{text: " " + icons.UI().Breadcrumb + " ", folder: folder, separator: true})

		if i == len(parts)-1 {
			m.add(crumb{text: part, last: true})
		} else {
			folder = filepath.Join(folder, part)
			m.add(crumb{text: part, folder: folder})
		}
	}
}

func (m *Model) add(c crumb) {
	start := 0

	if n := len(m.crumbs); n > 0 {
		start = m.crumbs[n-1].span.End
	}

	c.span = ui.Span{Start: start, End: start + lipgloss.Width(c.text)}
	m.crumbs = append(m.crumbs, c)
}

func (m *Model) at(x int) int {
	for i, c := range m.crumbs {
		if c.folder != "" && c.span.Contains(x-m.Area.X) {
			return i
		}
	}

	return none
}

func (m *Model) Update(msg tea.Msg) ui.Reply {
	m.hover = none
	mouse, ok := msg.(tea.MouseMsg)

	if !ok {
		return ui.Reply{}
	}

	m.layout()
	m.hover = m.at(mouse.X)

	if m.hover == none || !ui.IsLeftClick(mouse) {
		return ui.Reply{}
	}

	c := m.crumbs[m.hover]

	if !c.separator {
		return ui.Send(Reveal{Folder: c.folder})
	}

	m.opened = m.hover

	return ui.Send(Browse{Folder: c.folder, X: m.Area.X + c.span.Start, Y: m.Area.Y + 1})
}

func (m *Model) View() string {
	m.layout()
	var row strings.Builder

	for i, c := range m.crumbs {
		row.WriteString(m.render(c, i == m.hover || i == m.opened && m.browsing()))
	}

	return ansi.Truncate(row.String(), m.Area.W, "")
}

func (m *Model) render(c crumb, hovered bool) string {
	switch {
	case c.separator && hovered:
		return icons.Rounded("left", theme.CrumbHover) + theme.TabActive.Background(theme.CrumbHover).Render(icons.UI().Breadcrumb) + icons.Rounded("right", theme.CrumbHover)
	case c.separator:
		return lipgloss.NewStyle().Foreground(theme.Mix(theme.Muted, theme.Bg, separatorDimming)).Render(c.text)
	case c.last:
		return theme.TabActive.Render(c.text)
	case hovered:
		return theme.TabHover.Background(theme.CrumbHover).Render(c.text)
	}

	return theme.Tab.Render(c.text)
}

func (m *Model) ClickableAt(x, _ int) bool {
	m.layout()

	return m.at(x) != none
}
