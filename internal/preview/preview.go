package preview

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/glamour"
	glamouransi "github.com/charmbracelet/glamour/ansi"
	"github.com/charmbracelet/glamour/styles"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"tie/internal/editor"
	"tie/internal/icons"
	"tie/internal/ui"
)

const (
	wrapMargin    = 2
	glamourMargin = 2
	jsonIndent    = "  "
	farAway       = 1 << 30
)

var renderers = map[string]func(text string) string{
	".md":       func(text string) string { return text },
	".markdown": func(text string) string { return text },
	".json":     jsonAsMarkdown,
}

func Supports(path string) bool {
	_, ok := renderers[strings.ToLower(filepath.Ext(path))]
	return ok
}

func jsonAsMarkdown(text string) string {
	var pretty bytes.Buffer
	if json.Indent(&pretty, []byte(text), "", jsonIndent) == nil {
		text = pretty.String()
	}
	return "```json\n" + text + "\n```\n"
}

type Pane struct {
	links    []link
	code     []string
	selected selection
	top      int
	lines    []string
	version  int
	width    int
	images   string
	rendered bool
}

func (p *Pane) render(e *editor.Model, width int) {
	source := renderers[strings.ToLower(filepath.Ext(e.Path))](e.Buf.String())
	images := imageStamp(source, e.Path)
	if p.rendered && p.version == e.Buf.Version && p.width == width && p.images == images {
		return
	}
	p.links, p.code = findLinks(source), codeBlocks(source)
	if strings.ToLower(filepath.Ext(e.Path)) == ".json" {
		p.lines = markdownLines(source, width)
	} else {
		p.lines = renderWithImages(source, e.Path, width)
	}
	p.version, p.width, p.images, p.rendered = e.Buf.Version, width, images, true
}

func markdownLines(source string, width int) []string {
	text := source
	renderer, err := glamour.NewTermRenderer(glamour.WithStyles(style(width-wrapMargin)), glamour.WithWordWrap(width-wrapMargin), glamour.WithColorProfile(lipgloss.ColorProfile()))
	if err == nil {
		prepared, badges := badgesToTokens(source)
		text, err = renderer.Render(underlineSections(hideLinkTargets(prepared)))
		text = tokensToBadges(text, badges)
	}
	if err != nil {
		text = source
	}
	return strings.Split(strings.TrimRight(text, "\n"), "\n")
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
	if row := p.top + y; y >= 0 && row < len(p.lines) {
		return linkAt(p.lines[row], x, p.links)
	}
	return ""
}

func (p *Pane) CodeAt(x, y int) (string, bool) {
	row := p.top + y
	if y < 0 || row >= len(p.lines) || !isCopyButton(p.lines[row]) {
		return "", false
	}
	at := strings.Index(ansi.Strip(p.lines[row]), icons.UI().Copy)
	if column := len([]rune(ansi.Strip(p.lines[row])[:at])); x < column-1 || x > column+1 {
		return "", false
	}
	block := 0
	for _, line := range p.lines[:row] {
		if isCopyButton(line) {
			block++
		}
	}
	if block >= len(p.code) {
		return "", false
	}
	return p.code[block], true
}

func isCopyButton(line string) bool {
	text := ansi.Strip(line)
	return strings.Contains(text, "╭") && strings.Contains(text, icons.UI().Copy)
}

func style(width int) glamouransi.StyleConfig {
	config := styles.DarkStyleConfig
	for _, heading := range []*glamouransi.StyleBlock{&config.H2, &config.H3, &config.H4, &config.H5, &config.H6} {
		heading.Prefix = ""
	}
	config.HorizontalRule.Format = "\n" + strings.Repeat("─", max(1, width-glamourMargin)) + "\n"
	return config
}
