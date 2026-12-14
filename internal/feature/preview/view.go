package preview

import (
	"path/filepath"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"tie/internal/feature/editor"
	"tie/internal/feature/preview/internal/markdown"
	"tie/internal/ui/theme"
)

func (p *Pane) render(e *editor.Model, width int) {
	wanted := rendering{e.Buf.Version, width, theme.Generation, e.SyntaxTheme(), imageStamp(p.doc.Images, e.Path)}

	if p.rendered && p.drawn == wanted {
		return
	}

	if markdownExtensions[strings.ToLower(filepath.Ext(e.Path))] {
		p.doc = markdown.Render(e.Buf.String(), markdown.Options{Width: width, SyntaxTheme: e.SyntaxTheme(), Image: drawImage(e.Path)})
	} else {
		p.doc = markdown.Doc{Lines: markdown.Code(prettyJSON(e.Buf.String()), "json", e.SyntaxTheme(), width)}
	}

	wanted.images = imageStamp(p.doc.Images, e.Path)
	p.lines, p.drawn, p.rendered, p.found = p.doc.Lines, wanted, true, found{}
}

func (p *Pane) View(e *editor.Model, width, height int) string {
	p.render(e, width)
	p.scroll(0, height)
	out := make([]string, height)

	for y := range out {
		if i := p.top + y; i < len(p.lines) {
			out[y] = p.highlight(i, p.lines[i])
		}
	}

	return lipgloss.NewStyle().Width(width).MaxWidth(width).Render(strings.Join(out, "\n"))
}

func (p *Pane) HiddenAbove() bool { return p.top > 0 }

func (p *Pane) HiddenBelow(height int) bool { return p.top+height < len(p.lines) }

func (p *Pane) scroll(by, height int) {
	p.top = max(0, min(p.top+by, len(p.lines)-height))
}

var scrollKeys = map[string]func(height int) int{
	"up":     func(int) int { return -1 },
	"down":   func(int) int { return 1 },
	"pgup":   func(h int) int { return -h },
	"pgdown": func(h int) int { return h },
	"home":   func(int) int { return -farAway },
	"end":    func(int) int { return farAway },
}
