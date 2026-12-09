package explorer

import "slices"

func (m *tree) activate(i int) (open string) {
	if i < 0 || i >= len(m.nodes) {
		return ""
	}

	m.cursor = i
	n := m.nodes[i]

	if !n.dir {
		return n.path
	}

	m.expanded[n.path] = !m.expanded[n.path]
	m.refresh()

	return ""
}

var keyActions = map[string]func(m *tree) (open string){
	"up":               func(m *tree) string { return m.moveCursor(-1) },
	"down":             func(m *tree) string { return m.moveCursor(1) },
	"pageUp":           func(m *tree) string { return m.moveCursor(-m.visibleRows()) },
	"pageDown":         func(m *tree) string { return m.moveCursor(m.visibleRows()) },
	"toggleOrOpen":     (*tree).toggleOrOpen,
	"expandOrOpen":     (*tree).expandOrOpen,
	"collapseOrParent": (*tree).collapseOrParent,
}

func (m *tree) key(k string) (open string) {
	action, bound := keyActions[m.keymap[k]]

	if !bound || len(m.nodes) == 0 {
		return ""
	}

	open = action(m)
	m.follow()

	return open
}

func (m *tree) moveCursor(delta int) string {
	m.cursor = max(0, min(m.cursor+delta, len(m.nodes)-1))

	return ""
}

func (m *tree) toggleOrOpen() string {
	return m.activate(m.cursor)
}

func (m *tree) expandOrOpen() string {
	if m.current().dir && m.expanded[m.current().path] {
		return ""
	}

	return m.activate(m.cursor)
}

func (m *tree) collapseOrParent() string {
	if m.current().dir && m.expanded[m.current().path] {
		return m.activate(m.cursor)
	}

	if parent := m.parent(m.cursor); parent >= 0 {
		m.cursor = parent
	}

	return ""
}

func (m *tree) parent(i int) int {
	for j := i - 1; j >= 0; j-- {
		if m.nodes[j].depth < m.nodes[i].depth {
			return j
		}
	}

	return noRow
}

func (m *tree) follow() {
	if m.cursor < m.firstVisible {
		m.firstVisible = m.cursor
	} else if m.cursor >= m.firstVisible+m.visibleRows() {
		m.firstVisible = m.cursor - m.visibleRows() + 1
	}
}

func (m *tree) scroll(d int) {
	m.firstVisible = max(0, min(m.firstVisible+d, len(m.listed())-m.visibleRows()))
}

func (m *tree) cursorRow() int { return m.cursor - m.firstVisible }

func (m *tree) reveal(path string) {
	for _, dir := range m.foldersAbove(path) {
		m.expanded[dir] = true
	}

	m.selectPath(path)
}

func (m *tree) selectPath(path string) {
	m.refresh()

	if i := slices.IndexFunc(m.nodes, func(n node) bool { return n.path == path }); i >= 0 {
		m.cursor = i
	}

	m.follow()
}
