package filetree

import (
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"ide/internal/icons"
	"ide/internal/theme"
)

type Node struct {
	Path  string
	Depth int
	Dir   bool
}

type Model struct {
	Root         string
	ShowHidden   bool
	Nodes        []Node
	Cursor       int
	FirstVisible int
	Hover        int
	expanded     map[string]bool
	w, h         int
}

func New(root string, showHidden bool) *Model {
	m := &Model{Root: root, ShowHidden: showHidden, expanded: map[string]bool{}, Hover: -1}
	m.Refresh()
	return m
}

func (m *Model) SetSize(w, h int) { m.w, m.h = w, h }

func (m *Model) visibleRows() int { return max(1, m.h-1) }

func (m *Model) Refresh() {
	m.Nodes = nil
	m.walk(m.Root, 0)
	m.Cursor = max(0, min(m.Cursor, len(m.Nodes)-1))
}

func (m *Model) walk(dir string, depth int) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	sort.SliceStable(entries, func(i, j int) bool { return entries[i].IsDir() && !entries[j].IsDir() })
	for _, e := range entries {
		if !m.ShowHidden && strings.HasPrefix(e.Name(), ".") {
			continue
		}
		p := filepath.Join(dir, e.Name())
		m.Nodes = append(m.Nodes, Node{p, depth, e.IsDir()})
		if e.IsDir() && m.expanded[p] {
			m.walk(p, depth+1)
		}
	}
}

func (m *Model) follow() {
	if m.Cursor < m.FirstVisible {
		m.FirstVisible = m.Cursor
	} else if m.Cursor >= m.FirstVisible+m.visibleRows() {
		m.FirstVisible = m.Cursor - m.visibleRows() + 1
	}
}

func (m *Model) Scroll(d int) {
	m.FirstVisible = max(0, min(m.FirstVisible+d, len(m.Nodes)-m.visibleRows()))
}

func (m *Model) Activate(i int) (open string) {
	if i < 0 || i >= len(m.Nodes) {
		return ""
	}
	m.Cursor = i
	n := m.Nodes[i]
	if !n.Dir {
		return n.Path
	}
	m.expanded[n.Path] = !m.expanded[n.Path]
	m.Refresh()
	return ""
}

func (m *Model) Key(k string) (open string) {
	if len(m.Nodes) == 0 {
		return ""
	}
	n := m.Nodes[m.Cursor]
	switch k {
	case "up", "k":
		m.Cursor = max(0, m.Cursor-1)
	case "down", "j":
		m.Cursor = min(len(m.Nodes)-1, m.Cursor+1)
	case "pgup":
		m.Cursor = max(0, m.Cursor-m.visibleRows())
	case "pgdown":
		m.Cursor = min(len(m.Nodes)-1, m.Cursor+m.visibleRows())
	case "enter", "l", "right":
		if n.Dir && (k == "enter" || !m.expanded[n.Path]) {
			m.Activate(m.Cursor)
		} else if !n.Dir {
			return n.Path
		}
	case "left", "h":
		if n.Dir && m.expanded[n.Path] {
			m.Activate(m.Cursor)
		} else if parent := m.parent(m.Cursor); parent >= 0 {
			m.Cursor = parent
		}
	case "r":
		m.Refresh()
	}
	m.follow()
	return ""
}

func (m *Model) parent(i int) int {
	for j := i - 1; j >= 0; j-- {
		if m.Nodes[j].Depth < m.Nodes[i].Depth {
			return j
		}
	}
	return -1
}

func (m *Model) NodeAt(y int) int {
	i := m.FirstVisible + y - 1
	if y < 1 || i >= len(m.Nodes) {
		return -1
	}
	return i
}

const (
	chevronRight = "\uf460 "
	chevronDown  = "\uf47c "
	noChevron    = "  "
)

func (m *Model) View(focused bool) string {
	lines := []string{m.title()}
	for i := m.FirstVisible; i < len(m.Nodes) && len(lines) < m.h; i++ {
		lines = append(lines, m.row(i, focused))
	}
	return strings.Join(lines, "\n")
}

func (m *Model) title() string {
	return theme.Dir.Render(truncate(" "+strings.ToUpper(filepath.Base(m.Root)), m.w))
}

func (m *Model) row(i int, focused bool) string {
	n := m.Nodes[i]
	style, bg := m.rowStyle(i, focused)
	prefix := strings.Repeat("  ", n.Depth) + " " + m.chevron(n)
	icon := icons.For(n.Path, n.Dir, m.expanded[n.Path])
	name := truncate(filepath.Base(n.Path), m.w-lipgloss.Width(prefix)-3)
	row := style.Render(prefix) + icon.Render(bg) + style.Render(" "+name)
	return row + style.Render(strings.Repeat(" ", max(0, m.w-lipgloss.Width(row))))
}

func (m *Model) chevron(n Node) string {
	switch {
	case !n.Dir:
		return noChevron
	case m.expanded[n.Path]:
		return chevronDown
	default:
		return chevronRight
	}
}

func (m *Model) rowStyle(i int, focused bool) (lipgloss.Style, lipgloss.TerminalColor) {
	switch {
	case i == m.Cursor && focused:
		return theme.TreeSel, theme.SelBg
	case i == m.Cursor || i == m.Hover:
		return theme.TreeHover, theme.CursorRow
	default:
		return lipgloss.NewStyle(), lipgloss.NoColor{}
	}
}

func truncate(s string, w int) string {
	if w <= 0 {
		return ""
	}
	if lipgloss.Width(s) <= w {
		return s
	}
	r := []rune(s)
	for len(r) > 0 && lipgloss.Width(string(r)) > w-1 {
		r = r[:len(r)-1]
	}
	return string(r) + "…"
}
