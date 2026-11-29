// Package editor renders a buffer and turns keys and mouse events into edits.
package editor

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/mattn/go-runewidth"

	"ide/internal/buffer"
	"ide/internal/theme"
)

const tabWidth = 4

type Model struct {
	Buf   *buffer.Buffer
	Path  string
	Query string // search term to highlight

	hl        *highlighter
	top, left int // first visible row / display column
	w, h      int
	dragging  bool
}

func New(path, content string) *Model {
	return &Model{Buf: buffer.New(content), Path: path, hl: newHighlighter(path)}
}

func (m *Model) SetSize(w, h int) { m.w, m.h = w, h }

func (m *Model) gutterW() int { return len(fmt.Sprint(len(m.Buf.Lines))) + 2 }
func (m *Model) textW() int   { return max(1, m.w-m.gutterW()) }

func cellW(r rune, x int) int {
	switch r {
	case '\t':
		return tabWidth - x%tabWidth
	case '\r':
		return 0
	}
	return runewidth.RuneWidth(r)
}

func displayCol(line []rune, col int) int {
	x := 0
	for _, r := range line[:col] {
		x += cellW(r, x)
	}
	return x
}

// follow scrolls so the cursor is visible.
func (m *Model) follow() {
	c := m.Buf.Cursor
	if c.Row < m.top {
		m.top = c.Row
	} else if c.Row >= m.top+m.h {
		m.top = c.Row - m.h + 1
	}
	x := displayCol(m.Buf.Lines[c.Row], c.Col)
	if x < m.left {
		m.left = x
	} else if x >= m.left+m.textW() {
		m.left = x - m.textW() + 1
	}
}

func (m *Model) Scroll(d int) { m.top = max(0, min(m.top+d, len(m.Buf.Lines)-1)) }

// posAt maps a point inside the editor to a buffer position.
func (m *Model) posAt(x, y int) buffer.Pos {
	row := max(0, min(m.top+y, len(m.Buf.Lines)-1))
	target := m.left + x - m.gutterW()
	line := m.Buf.Lines[row]
	col, dx := 0, 0
	for col < len(line) && dx+cellW(line[col], dx) <= target {
		dx += cellW(line[col], dx)
		col++
	}
	return buffer.Pos{Row: row, Col: col}
}

func leadingSpace(l []rune) string {
	i := 0
	for i < len(l) && (l[i] == ' ' || l[i] == '\t') {
		i++
	}
	return string(l[:i])
}

func (m *Model) Key(msg tea.KeyMsg) {
	b := m.Buf
	c := b.Cursor
	page := max(1, m.h-1)
	move := func(p buffer.Pos, extend bool) { b.MoveTo(p, extend) }
	switch msg.Type {
	case tea.KeyRunes:
		b.Insert(string(msg.Runes))
	case tea.KeySpace:
		b.Insert(" ")
	case tea.KeyTab:
		b.Insert("\t")
	case tea.KeyEnter:
		b.Insert("\n" + leadingSpace(b.Lines[c.Row][:c.Col]))
	case tea.KeyBackspace:
		b.Backspace()
	case tea.KeyDelete:
		b.Delete()
	case tea.KeyCtrlZ:
		b.Undo()
	case tea.KeyCtrlY:
		b.Redo()
	case tea.KeyCtrlA:
		b.Select(buffer.Pos{}, b.End())
	case tea.KeyLeft, tea.KeyShiftLeft:
		move(b.Prev(c), msg.Type == tea.KeyShiftLeft)
	case tea.KeyRight, tea.KeyShiftRight:
		move(b.Next(c), msg.Type == tea.KeyShiftRight)
	case tea.KeyUp, tea.KeyShiftUp:
		move(buffer.Pos{Row: c.Row - 1, Col: c.Col}, msg.Type == tea.KeyShiftUp)
	case tea.KeyDown, tea.KeyShiftDown:
		move(buffer.Pos{Row: c.Row + 1, Col: c.Col}, msg.Type == tea.KeyShiftDown)
	case tea.KeyHome, tea.KeyShiftHome:
		move(buffer.Pos{Row: c.Row}, msg.Type == tea.KeyShiftHome)
	case tea.KeyEnd, tea.KeyShiftEnd:
		move(buffer.Pos{Row: c.Row, Col: len(b.Lines[c.Row])}, msg.Type == tea.KeyShiftEnd)
	case tea.KeyPgUp:
		move(buffer.Pos{Row: c.Row - page, Col: c.Col}, false)
	case tea.KeyPgDown:
		move(buffer.Pos{Row: c.Row + page, Col: c.Col}, false)
	case tea.KeyCtrlHome:
		move(buffer.Pos{}, false)
	case tea.KeyCtrlEnd:
		move(b.End(), false)
	default:
		return
	}
	m.follow()
}

// Mouse handles an event whose X/Y are relative to the editor's top-left corner.
func (m *Model) Mouse(msg tea.MouseMsg) {
	switch {
	case msg.Button == tea.MouseButtonWheelUp:
		m.Scroll(-3)
	case msg.Button == tea.MouseButtonWheelDown:
		m.Scroll(3)
	case msg.Action == tea.MouseActionPress && msg.Button == tea.MouseButtonLeft:
		p := m.posAt(msg.X, msg.Y)
		m.Buf.MoveTo(p, msg.Shift)
		if !msg.Shift {
			m.Buf.Select(p, p)
		}
		m.dragging = true
	case msg.Action == tea.MouseActionMotion && m.dragging:
		m.Buf.MoveTo(m.posAt(msg.X, msg.Y), true)
		m.follow() // dragging past an edge scrolls
	case msg.Action == tea.MouseActionRelease:
		m.dragging = false
	}
}

// FindNext selects the next (or previous) match of q from the cursor.
func (m *Model) FindNext(q string, back bool) bool {
	from := m.Buf.Cursor
	if a, _, ok := m.Buf.Selection(); ok {
		from = a
	}
	p, ok := m.Buf.Find(q, from, back)
	if ok {
		m.Buf.Select(p, buffer.Pos{Row: p.Row, Col: p.Col + len([]rune(q))})
		m.follow()
	}
	return ok
}

// --- rendering ---

type cell struct {
	fg                    lipgloss.Color
	sel, match, cur, line bool
}

var styleCache = map[cell]lipgloss.Style{}

func (c cell) style() lipgloss.Style {
	if s, ok := styleCache[c]; ok {
		return s
	}
	s := lipgloss.NewStyle()
	if c.fg != "" {
		s = s.Foreground(c.fg)
	}
	switch {
	case c.sel:
		s = s.Background(theme.SelBg)
	case c.match:
		s = s.Background(theme.MatchBg)
	case c.line:
		s = s.Background(theme.CursorRow)
	}
	if c.cur {
		s = s.Reverse(true)
	}
	styleCache[c] = s
	return s
}

func (m *Model) View(focused bool) string {
	b := m.Buf
	m.hl.update(b.Lines, b.String(), b.Version)
	selA, selZ, hasSel := b.Selection()
	gw, tw := m.gutterW(), m.textW()

	var out strings.Builder
	for y := 0; y < m.h; y++ {
		row := m.top + y
		if row >= len(b.Lines) {
			out.WriteString(theme.Gutter.Render(fmt.Sprintf("%*s ", gw-1, "~")))
			out.WriteString("\n")
			continue
		}
		curRow := focused && row == b.Cursor.Row
		gs := theme.Gutter
		if row == b.Cursor.Row {
			gs = theme.GutterActive
		}
		out.WriteString(gs.Render(fmt.Sprintf("%*d ", gw-1, row+1)))

		matches := map[int]bool{}
		for _, start := range b.MatchesInLine(row, m.Query) {
			for i := start; i < start+len([]rune(m.Query)); i++ {
				matches[i] = true
			}
		}

		var seg strings.Builder
		var segCell cell
		flush := func() {
			if seg.Len() > 0 {
				out.WriteString(segCell.style().Render(seg.String()))
				seg.Reset()
			}
		}
		line := append(b.Lines[row][:len(b.Lines[row]):len(b.Lines[row])], ' ') // extra cell for the EOL cursor
		x, used := 0, 0
		for col, r := range line {
			w := cellW(r, x)
			if x >= m.left && x+w <= m.left+tw {
				p := buffer.Pos{Row: row, Col: col}
				c := cell{
					fg:    m.hl.color(row, col),
					sel:   hasSel && !p.Less(selA) && p.Less(selZ),
					match: matches[col],
					cur:   focused && p == b.Cursor,
					line:  curRow,
				}
				s := string(r)
				switch r {
				case '\t':
					s = strings.Repeat(" ", w)
				case '\r':
					s, w = "", 0
				}
				if c != segCell {
					flush()
					segCell = c
				}
				seg.WriteString(s)
				used += w
			}
			x += w
		}
		flush()
		if curRow && used < tw {
			out.WriteString(cell{line: true}.style().Render(strings.Repeat(" ", tw-used)))
		}
		out.WriteString("\n")
	}
	return strings.TrimSuffix(out.String(), "\n")
}

func (m *Model) Dragging() bool { return m.dragging }
