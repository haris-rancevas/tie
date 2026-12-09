package explorer

import (
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"tie/internal/core/git"
	"tie/internal/feature/editor"
)

const (
	noRow          = -1
	hiddenPrefix   = "."
	minVisibleRows = 1
)

type node struct {
	path  string
	depth int
	dir   bool
}

type tree struct {
	root         string
	showHidden   bool
	showIgnored  bool
	nodes        []node
	cursor       int
	firstVisible int
	hover        int
	active       string
	dragged      string
	imageRow     int
	dropInto     string
	leftOrigin   bool
	expanded     map[string]bool
	keymap       map[string]string
	gitStatuses  map[string]git.FileStatus
	problems     map[string]editor.ProblemCount
	worstInside  map[string]editor.Severity
	ignored      map[string]bool
	w, h         int
}

func newTree(root string, showHidden bool, keymap map[string]string) *tree {
	m := &tree{root: root, showHidden: showHidden, keymap: keymap, expanded: map[string]bool{}, hover: noRow}
	m.refresh()

	return m
}

func (m *tree) isHidden(name, path string) bool {
	return !m.showHidden && strings.HasPrefix(name, hiddenPrefix) || !m.showIgnored && m.ignored[path]
}

func (m *tree) setKeymap(keymap map[string]string) { m.keymap = keymap }

func (m *tree) setSize(w, h int) { m.w, m.h = w, h }

func (m *tree) visibleRows() int { return max(minVisibleRows, m.h) }

func (m *tree) refresh() {
	selected := m.currentPath()
	m.nodes = nil
	m.walk(m.root, rootChildLevel)

	if i := slices.IndexFunc(m.nodes, func(n node) bool { return n.path == selected }); i >= 0 {
		m.cursor = i
	}

	m.cursor = max(0, min(m.cursor, len(m.nodes)-1))
}

func (m *tree) openDirs() []string {
	dirs := []string{m.root}

	for _, n := range m.nodes {
		if n.dir && m.expanded[n.path] {
			dirs = append(dirs, n.path)
		}
	}

	return dirs
}

func (m *tree) walk(dir string, depth int) {
	entries, err := os.ReadDir(dir)

	if err != nil {
		return
	}

	sort.SliceStable(entries, func(i, j int) bool { return entries[i].IsDir() && !entries[j].IsDir() })

	for _, e := range entries {
		p := filepath.Join(dir, e.Name())

		if m.isHidden(e.Name(), p) {
			continue
		}

		m.nodes = append(m.nodes, node{path: p, depth: depth, dir: e.IsDir()})

		if e.IsDir() && m.expanded[p] {
			m.walk(p, depth+childLevelDepth)
		}
	}
}

func (m *tree) current() node { return m.nodes[m.cursor] }

func (m *tree) currentPath() string {
	if len(m.nodes) == 0 {
		return m.root
	}

	return m.current().path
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
		if !m.hiddenByDrag(n.path) {
			rows = append(rows, i)
		}
	}

	return rows
}
