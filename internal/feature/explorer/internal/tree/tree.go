package tree

import (
	"slices"

	"tie/internal/core/diag"
	"tie/internal/core/git"
	"tie/internal/feature/explorer/internal/tree/internal/listing"
)

const (
	noRow          = -1
	hiddenPrefix   = "."
	minVisibleRows = 1
)

type tree struct {
	root         string
	showHidden   bool
	showIgnored  bool
	nodes        []listing.Node
	cursor       int
	firstVisible int
	hover        int
	pointed      bool
	active       string
	dragged      string
	imageRow     int
	dropInto     string
	leftOrigin   bool
	expanded     map[string]bool
	keymap       map[string]string
	gitStatuses  map[string]git.FileStatus
	problems     map[string]diag.ProblemCount
	worstInside  map[string]diag.Severity
	ignored      map[string]bool
	edit         *edit
	w, h         int
}

func newTree(root string, showHidden bool, keymap map[string]string) *tree {
	m := &tree{root: root, showHidden: showHidden, keymap: keymap, expanded: map[string]bool{}, hover: noRow}
	m.refresh()

	return m
}

func (m *tree) setKeymap(keymap map[string]string) { m.keymap = keymap }

func (m *tree) setSize(w, h int) { m.w, m.h = w, h }

func (m *tree) visibleRows() int { return max(minVisibleRows, m.h) }

func (m *tree) refresh() {
	selected := m.currentPath()
	opts := listing.Options{Expanded: m.expanded, Ignored: m.ignored, ShowHidden: m.showHidden, ShowIgnored: m.showIgnored}
	m.nodes = m.withNewItemRow(opts.Read(m.root))

	if i := m.indexOf(selected); i >= 0 {
		m.cursor = i
	}

	m.cursor = max(0, min(m.cursor, len(m.nodes)-1))
}

func (m *tree) openDirs() []string {
	dirs := []string{m.root}

	for _, n := range m.nodes {
		if n.Dir && m.expanded[n.Path] {
			dirs = append(dirs, n.Path)
		}
	}

	return dirs
}

func (m *tree) current() listing.Node { return m.nodes[m.cursor] }

func (m *tree) currentPath() string {
	if len(m.nodes) == 0 {
		return m.root
	}

	return m.current().Path
}

func (m *tree) nodeAt(y int) int {
	rows := m.listed()
	i := m.firstVisible + y

	if y < 0 || i >= len(rows) {
		return noRow
	}

	return rows[i]
}

func (m *tree) listed() []int {
	var rows []int

	for i, n := range m.nodes {
		if !m.hiddenByDrag(n.Path) {
			rows = append(rows, i)
		}
	}

	return rows
}

func (m *tree) indexOf(path string) int {
	return slices.IndexFunc(m.nodes, func(n listing.Node) bool { return n.Path == path })
}
