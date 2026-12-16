package preview

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"tie/internal/feature/editor"
	"tie/internal/feature/preview/internal/markdown"
	"tie/internal/ui"
)

const (
	jsonIndent = "  "
	farAway    = 1 << 30
)

var markdownExtensions = map[string]bool{".md": true, ".markdown": true}

func Supports(path string) bool {
	ext := strings.ToLower(filepath.Ext(path))

	return markdownExtensions[ext] || ext == ".json"
}

func prettyJSON(text string) string {
	var pretty bytes.Buffer

	if json.Indent(&pretty, []byte(text), "", jsonIndent) == nil {
		return pretty.String()
	}

	return text
}

type rendering struct {
	version, width, generation  int
	syntaxTheme, images, copied string
}

type Pane struct {
	doc      markdown.Doc
	lines    []string
	selected selection
	found    found
	top      int
	drawn    rendering
	rendered bool
	pointer  pointer
	copied   string
}

func (p *Pane) Key(msg tea.KeyMsg, e *editor.Model, width, height int) {
	p.render(e, width)

	if step, ok := scrollKeys[msg.String()]; ok {
		p.scroll(step(height), height)
	}
}

func (p *Pane) Mouse(msg tea.MouseMsg, e *editor.Model, width, height int) (clickedLink string) {
	p.render(e, width)

	switch {
	case ui.IsWheel(msg):
		p.scroll(ui.WheelDelta(msg), height)
	case ui.IsLeftClick(msg):
		if link := p.LinkAt(msg.X, msg.Y); link != "" {
			p.selected = selection{}

			return link
		}

		p.selectMouse(msg)
	case msg.Button == tea.MouseButtonLeft || msg.Action == tea.MouseActionRelease:
		p.selectMouse(msg)
	}

	return ""
}

func (p *Pane) LinkAt(x, y int) string {
	link, _ := hotspotAt(p.doc.Links, p.top+y, x)

	return link.Target
}

func (p *Pane) CodeAt(x, y int) (string, bool) {
	button, ok := hotspotAt(p.doc.Copies, p.top+y, x)

	return button.Target, ok
}
