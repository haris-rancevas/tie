package rendering

import (
	"image"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"tie/internal/core/buffer"
	"tie/internal/core/diag"
	"tie/internal/core/git"
	"tie/internal/feature/editor/highlighting"
	"tie/internal/feature/editor/internal/minimap"
	"tie/internal/feature/editor/internal/viewport"
	"tie/internal/ui/media"
	"tie/internal/ui/theme"
)

type Renderer struct {
	*viewport.Viewport
	highlighter   *highlighting.Highlighter
	link          link
	query, ghost  string
	diags         []diag.Diag
	gitLines      map[int]git.LineChange
	gitGeneration int
	minimap       struct {
		key   minimapKey
		image image.Image
	}
}

func New(v *viewport.Viewport, path, theme string) *Renderer {
	return &Renderer{Viewport: v, highlighter: highlighting.New(path, theme)}
}

func (m *Renderer) SetTheme(path, theme string) { m.highlighter = highlighting.New(path, theme) }

func (m *Renderer) View(focused bool) string {
	b := m.Buf
	m.highlighter.Update(b.String, b.Lines, b.Version)
	lines := make([]string, m.Height())
	rows := m.VisibleRows()

	for y := range lines {
		lines[y] = m.emptyRow()

		if y < len(rows) {
			lines[y] = m.gutter(rows[y]) + m.renderLine(rows[y], focused)
		}
	}

	return strings.Join(lines, "\n")
}

type link struct {
	start, end buffer.Pos
	on         bool
}

func (m *Renderer) SetLink(start, end buffer.Pos) { m.link = link{start, end, true} }

func (m *Renderer) ClearLink() { m.link = link{} }

func (m *Renderer) Link() (start, end buffer.Pos, ok bool) {
	return m.link.start, m.link.end, m.link.on
}

type minimapKey struct {
	version, highlighted, top, first, last, rows, gitGeneration, themeGeneration int
}

func (m *Renderer) MinimapView(id string) []string {
	overview := m.Minimap()
	overview.Color, overview.Git = m.highlighter.Color, m.gitLines
	key := minimapKey{m.Buf.Version, m.highlighter.Version(), overview.Top(), overview.FirstShown, overview.LastShown, overview.Rows(), m.gitGeneration, theme.Generation}

	if m.minimap.image == nil || m.minimap.key != key {
		m.minimap.image, m.minimap.key = overview.Image(), key
	}

	return media.Picture(m.minimap.image, minimap.Cols, overview.Rows(), id)
}

func (m *Renderer) Language() string { return m.highlighter.Language() }

func (m *Renderer) Highlight() tea.Cmd {
	return m.highlighter.Background(m.Buf.String, m.Buf.Lines, m.Buf.Version)
}
