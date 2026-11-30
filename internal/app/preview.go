package app

import (
	"ide/internal/ui"
	"path/filepath"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/glamour"
	glamouransi "github.com/charmbracelet/glamour/ansi"
	"github.com/charmbracelet/glamour/styles"
	"github.com/charmbracelet/lipgloss"

	"ide/internal/editor"
	"ide/internal/theme"
)

type preview struct {
	top      int
	lines    []string
	version  int
	width    int
	rendered bool
}

func isMarkdown(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".md", ".markdown":
		return true
	}
	return false
}

func (m *Model) togglePreview(e *editor.Model) tea.Cmd {
	if !isMarkdown(e.Path) {
		return nil
	}
	if m.previews[e] != nil {
		delete(m.previews, e)
	} else {
		m.previews[e] = &preview{}
	}
	return nil
}

func (m *Model) preview(e *editor.Model) *preview {
	if e == nil {
		return nil
	}
	return m.previews[e]
}

func (p *preview) render(e *editor.Model, width int) {
	if p.rendered && p.version == e.Buf.Version && p.width == width {
		return
	}
	text := e.Buf.String()
	renderer, err := glamour.NewTermRenderer(glamour.WithStyles(previewStyle()), glamour.WithWordWrap(width-2), glamour.WithColorProfile(lipgloss.ColorProfile()))
	if err == nil {
		text, err = renderer.Render(text)
	}
	if err != nil {
		text = e.Buf.String()
	}
	p.lines = strings.Split(strings.TrimRight(text, "\n"), "\n")
	p.version, p.width, p.rendered = e.Buf.Version, width, true
}

func (p *preview) view(e *editor.Model, width, height int) string {
	p.render(e, width)
	p.scroll(0, height)
	out := make([]string, height)
	for y := range out {
		if i := p.top + y; i < len(p.lines) {
			out[y] = p.lines[i]
		}
	}
	return lipgloss.NewStyle().Width(width).MaxWidth(width).Render(strings.Join(out, "\n"))
}

func (p *preview) scroll(by, height int) {
	p.top = max(0, min(p.top+by, len(p.lines)-height))
}

var previewScrollKeys = map[string]func(height int) int{
	"up":     func(int) int { return -1 },
	"down":   func(int) int { return 1 },
	"pgup":   func(h int) int { return -h },
	"pgdown": func(h int) int { return h },
	"home":   func(int) int { return -1 << 30 },
	"end":    func(int) int { return 1 << 30 },
}

func (m *Model) previewKey(p *preview, msg tea.KeyMsg) {
	p.render(m.activeEditor(), m.w-m.editorX())
	if step, ok := previewScrollKeys[msg.String()]; ok {
		p.scroll(step(m.bodyHeight()), m.bodyHeight())
	}
}

func (m *Model) previewMouse(p *preview, msg tea.MouseMsg) {
	p.render(m.activeEditor(), m.w-m.editorX())
	if ui.IsWheel(msg) {
		p.scroll(ui.WheelDelta(msg), m.bodyHeight())
	}
	m.focusEditorOnClick(msg)
}

const (
	codeLabel    = "Code"
	previewLabel = "Preview"
)

func (m *Model) previewSwitch() string {
	e := m.activeEditor()
	m.previewSwitchArea = ui.Span{}
	if e == nil || !isMarkdown(e.Path) {
		return ""
	}
	code, view := theme.TabActive, theme.Tab
	if m.preview(e) != nil {
		code, view = theme.Tab, theme.TabActive
	}
	switcher := code.Render(codeLabel) + "  " + view.Render(previewLabel) + strings.Repeat(" ", barPadding+1)
	start := m.w - lipgloss.Width(switcher)
	m.previewSwitchArea = ui.Span{Start: start, End: m.w}
	return switcher
}

func (m *Model) previewSwitchMouse(msg tea.MouseMsg) bool {
	if !m.previewSwitchArea.Contains(msg.X) || m.previewSwitchArea.End == 0 {
		return false
	}
	if ui.IsLeftClick(msg) {
		previewStart := m.previewSwitchArea.Start + lipgloss.Width(codeLabel) + 2
		wantPreview := msg.X >= previewStart
		if e := m.activeEditor(); wantPreview != (m.preview(e) != nil) {
			m.togglePreview(e)
		}
	}
	return true
}

func previewStyle() glamouransi.StyleConfig {
	style := styles.DarkStyleConfig
	for _, heading := range []*glamouransi.StyleBlock{&style.H2, &style.H3, &style.H4, &style.H5, &style.H6} {
		heading.Prefix = ""
	}
	return style
}
