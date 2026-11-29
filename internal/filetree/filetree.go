// Package filetree is the sidebar file explorer.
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
	Root     string
	Nodes    []Node
	Cursor   int
	Top      int // first visible node
	Hover    int // node under the mouse, -1 for none
	expanded map[string]bool
	w, h     int
}

func New(root string) *Model {
	m := &Model{Root: root, expanded: map[string]bool{}, Hover: -1}
	m.Refresh()
	return m
}

func (m *Model) SetSize(w, h int) { m.w, m.h = w, h }

func (m *Model) rows() int { return max(1, m.h-1) } // first row is the root title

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
		if strings.HasPrefix(e.Name(), ".") { // hide dotfiles (.git etc.)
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
	if m.Cursor < m.Top {
		m.Top = m.Cursor
	} else if m.Cursor >= m.Top+m.rows() {
		m.Top = m.Cursor - m.rows() + 1
	}
}

func (m *Model) Scroll(d int) {
	m.Top = max(0, min(m.Top+d, len(m.Nodes)-m.rows()))
}

// Activate toggles a directory or returns the file path to open.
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

// Key handles navigation; returns a file path when one should be opened.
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
		m.Cursor = max(0, m.Cursor-m.rows())
	case "pgdown":
		m.Cursor = min(len(m.Nodes)-1, m.Cursor+m.rows())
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

// NodeAt maps a row inside the sidebar to a node index (-1 if none).
func (m *Model) NodeAt(y int) int {
	i := m.Top + y - 1
	if y < 1 || i >= len(m.Nodes) {
		return -1
	}
	return i
}

func (m *Model) View(focused bool) string {
	title := theme.Dir.Render(truncate(" "+strings.ToUpper(filepath.Base(m.Root)), m.w))
	lines := []string{title}
	for i := m.Top; i < len(m.Nodes) && len(lines) < m.h; i++ {
		n := m.Nodes[i]
		open := m.expanded[n.Path]
		chev := "  "
		if n.Dir {
			chev = " " // nf-oct-chevron_right
			if open {
				chev = " " // nf-oct-chevron_down
			}
		}
		var style lipgloss.Style
		var bg lipgloss.TerminalColor = lipgloss.NoColor{}
		switch {
		case i == m.Cursor && focused:
			style, bg = theme.TreeSel, theme.SelBg
		case i == m.Cursor || i == m.Hover:
			style, bg = theme.TreeHover, theme.CursorRow
		}
		name := filepath.Base(n.Path)
		indent := strings.Repeat("  ", n.Depth) + " "
		ic := icons.For(n.Path, n.Dir, open)
		text := truncate(name, m.w-lipgloss.Width(indent+chev)-3)
		row := style.Render(indent+chev) + ic.Render(bg) + style.Render(" "+text)
		if pad := m.w - lipgloss.Width(row); pad > 0 {
			row += style.Render(strings.Repeat(" ", pad))
		}
		lines = append(lines, row)
	}
	return strings.Join(lines, "\n")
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
