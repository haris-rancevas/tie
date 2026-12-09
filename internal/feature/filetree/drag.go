package filetree

import (
	"path/filepath"
	"slices"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"tie/internal/core/files"
	"tie/internal/ui/theme"
)

const (
	NoRow           = -1
	noDropFolder    = ""
	imageOffset     = 1
	topImageRow     = 0
	rootChildLevel  = 0
	childLevelDepth = 1
)

type Move struct{ From, Into string }

func (m *Model) StartDrag(i int) {
	if i >= 0 && i < len(m.Nodes) {
		m.dragged, m.dropInto, m.leftOrigin, m.imageRow = m.Nodes[i].Path, noDropFolder, false, NoRow
	}
}

func (m *Model) Dragging() bool { return m.dragged != "" }

func (m *Model) DragMoved() bool { return m.Dragging() && m.leftOrigin }

func (m *Model) StillOnOrigin() bool { return m.Dragging() && !m.leftOrigin }

func (m *Model) CanDrop() bool { return m.dropInto != noDropFolder }

func (m *Model) DragOver(y int) {
	m.leftOrigin = m.leftOrigin || m.NodeAt(y) != m.draggedIndex()
	i := m.NodeAt(y)
	m.dropInto = m.dropFolder(m.targetAt(i))
	m.imageRow = m.imageRowFor(y)
}

func (m *Model) draggedIndex() int {
	return slices.IndexFunc(m.Nodes, func(n Node) bool { return n.Path == m.dragged })
}

func (m *Model) hiddenByDrag(path string) bool {
	return m.DragMoved() && within(path, m.dragged)
}

func within(path, dir string) bool {
	return path == dir || strings.HasPrefix(path, dir+string(filepath.Separator))
}

func (m *Model) imageRowFor(pointer int) int {
	return max(pointer+imageOffset, topImageRow)
}

func (m *Model) targetAt(i int) string {
	if i < 0 {
		return m.Root
	}

	if m.Nodes[i].Dir {
		return m.Nodes[i].Path
	}

	return filepath.Dir(m.Nodes[i].Path)
}

func (m *Model) dropFolder(folder string) string {
	if files.Stays(m.dragged, folder) {
		return noDropFolder
	}

	return folder
}

func (m *Model) DragAway() {
	m.dropInto, m.leftOrigin, m.imageRow = noDropFolder, true, NoRow
}

func (m *Model) StopDrag() {
	m.dragged, m.dropInto, m.leftOrigin, m.imageRow = "", noDropFolder, false, NoRow
}

func (m *Model) Drop() (Move, bool) {
	move := Move{From: m.dragged, Into: m.dropInto}
	m.StopDrag()

	return move, move.Into != noDropFolder
}

func (m *Model) inDropBand(path string) bool {
	return m.dropInto != noDropFolder && within(path, m.dropInto)
}

func (m *Model) dragRowStyle(i int) (lipgloss.Style, lipgloss.TerminalColor) {
	style, bg := plainRow()

	if m.inDropBand(m.Nodes[i].Path) {
		style, bg = theme.TreeDrop, theme.HoverBg
	}

	return style, bg
}

func (m *Model) withDragImage(lines []string) []string {
	i := m.draggedIndex()
	at := min(m.imageRow, len(lines))

	if !m.DragMoved() || i < 0 || m.imageRow == NoRow || at >= m.h {
		return lines
	}

	n := m.Nodes[i]
	n.Depth = m.landingDepth(n)
	image := m.render(n, theme.TreeSel, theme.SelBg)

	lines = slices.Insert(lines, at, image)

	return lines[:min(len(lines), m.h)]
}

func (m *Model) landingDepth(n Node) int {
	switch target := slices.IndexFunc(m.Nodes, func(t Node) bool { return t.Path == m.dropInto }); {
	case m.dropInto == noDropFolder:
		return n.Depth
	case target < 0:
		return rootChildLevel
	default:
		return m.Nodes[target].Depth + childLevelDepth
	}
}

func plainRow() (lipgloss.Style, lipgloss.TerminalColor) {
	return lipgloss.NewStyle(), lipgloss.NoColor{}
}
