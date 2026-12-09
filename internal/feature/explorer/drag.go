package explorer

import (
	"path/filepath"
	"slices"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"tie/internal/core/files"
	"tie/internal/ui/theme"
)

const (
	notDragging     = ""
	noDropFolder    = ""
	imageOffset     = 1
	rootChildLevel  = 0
	childLevelDepth = 1
)

type itemMove struct{ from, into string }

func (m *tree) startDrag(i int) {
	if i >= 0 && i < len(m.nodes) {
		m.dragged, m.dropInto, m.leftOrigin, m.imageRow = m.nodes[i].path, noDropFolder, false, noRow
	}
}

func (m *tree) dragging() bool { return m.dragged != notDragging }

func (m *tree) dragMoved() bool { return m.dragging() && m.leftOrigin }

func (m *tree) stillOnOrigin() bool { return m.dragging() && !m.leftOrigin }

func (m *tree) canDrop() bool { return m.dropInto != noDropFolder }

func (m *tree) dragOver(y int) {
	m.leftOrigin = m.leftOrigin || m.nodeAt(y) != m.draggedIndex()
	i := m.nodeAt(y)
	m.dropInto = m.dropFolder(m.targetAt(i))
	m.imageRow = m.imageRowFor(y)
}

func (m *tree) draggedIndex() int {
	return slices.IndexFunc(m.nodes, func(n node) bool { return n.path == m.dragged })
}

func (m *tree) hiddenByDrag(path string) bool {
	return m.dragMoved() && within(path, m.dragged)
}

func within(path, dir string) bool {
	return path == dir || strings.HasPrefix(path, dir+string(filepath.Separator))
}

func (m *tree) imageRowFor(pointer int) int {
	return max(pointer+imageOffset, 0)
}

func (m *tree) targetAt(i int) string {
	if i < 0 {
		return m.root
	}

	if m.nodes[i].dir {
		return m.nodes[i].path
	}

	return filepath.Dir(m.nodes[i].path)
}

func (m *tree) dropFolder(folder string) string {
	if files.Stays(m.dragged, folder) {
		return noDropFolder
	}

	return folder
}

func (m *tree) dragAway() {
	m.dropInto, m.leftOrigin, m.imageRow = noDropFolder, true, noRow
}

func (m *tree) stopDrag() {
	m.dragged, m.dropInto, m.leftOrigin, m.imageRow = notDragging, noDropFolder, false, noRow
}

func (m *tree) drop() (itemMove, bool) {
	move := itemMove{from: m.dragged, into: m.dropInto}
	m.stopDrag()

	return move, move.into != noDropFolder
}

func (m *tree) inDropBand(path string) bool {
	return m.dropInto != noDropFolder && within(path, m.dropInto)
}

func (m *tree) dragRowStyle(i int) (lipgloss.Style, lipgloss.TerminalColor) {
	style, bg := plainRow()

	if m.inDropBand(m.nodes[i].path) {
		style, bg = theme.TreeDrop, theme.HoverBg
	}

	return style, bg
}

func (m *tree) withDragImage(lines []string) []string {
	i := m.draggedIndex()
	at := min(m.imageRow, len(lines))

	if !m.dragMoved() || i < 0 || m.imageRow == noRow || at >= m.h {
		return lines
	}

	n := m.nodes[i]
	n.depth = m.landingDepth(n)
	image := m.render(n, theme.TreeSel, theme.SelBg)

	lines = slices.Insert(lines, at, image)

	return lines[:min(len(lines), m.h)]
}

func (m *tree) landingDepth(n node) int {
	switch target := slices.IndexFunc(m.nodes, func(t node) bool { return t.path == m.dropInto }); {
	case m.dropInto == noDropFolder:
		return n.depth
	case target < 0:
		return rootChildLevel
	default:
		return m.nodes[target].depth + childLevelDepth
	}
}

func plainRow() (lipgloss.Style, lipgloss.TerminalColor) {
	return lipgloss.NewStyle(), lipgloss.NoColor{}
}
