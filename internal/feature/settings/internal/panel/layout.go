package panel

import (
	"strings"

	"github.com/charmbracelet/lipgloss"

	"tie/internal/ui/icons"
)

type layout struct {
	p          *Model
	width      int
	focused    bool
	lines      []line
	headerSize int
	afterGroup bool
}

func (p *Model) layout(width int, focused bool) []line {
	category := p.schema.Categories[p.section()]
	title := " " + icons.Leading(category.Icon, lipgloss.NoColor{}) + muted(category.Name)
	l := &layout{p: p, width: width, focused: focused, lines: []line{{title, -1, false}, {"", -1, false}}}
	l.headerSize = len(l.lines)

	for i, r := range p.rows() {
		if r.section == p.section() {
			l.add(i, r)
		}
	}

	if category.Preview && p.preview != nil {
		l.lines = append(l.lines, p.previewLines(width)...)
	}

	if category.Changelog {
		l.lines = append(l.lines, p.changelogLines(width)...)
	}

	return l.lines
}

func (l *layout) add(i int, r row) {
	switch r.kind {
	case rowGroup:
		l.group(r)
	case rowSetting:
		l.setting(i, r)
	case rowBinding:
		l.binding(i, r)
	}
}

func (l *layout) started() bool { return len(l.lines) > l.headerSize }

func (l *layout) group(r row) {
	if l.started() {
		l.lines = append(l.lines, blankLines(groupGap)...)
	}

	l.lines = append(l.lines, line{muted(" " + r.title), -1, false})
	l.lines = append(l.lines, blankLines(itemGap)...)
	l.afterGroup = true
}

func (l *layout) setting(i int, r row) {
	if l.started() {
		l.lines = append(l.lines, l.p.rule(l.width))
	}

	l.lines = append(l.lines, l.p.settingBlock(i, r, l.width, l.p.valueColumn(r.section), l.focused)...)
}

func (l *layout) binding(i int, r row) {
	if !l.afterGroup {
		l.lines = append(l.lines, l.p.rule(l.width))
	}

	l.afterGroup = false
	l.lines = append(l.lines, line{l.p.bindingText(i, r, l.width, l.focused), i, r.binding.IsClick()})

	for _, text := range wrap(l.p.note(i, r), l.width-sideMargin) {
		l.lines = append(l.lines, line{muted(strings.Repeat(" ", sideMargin) + text), -1, false})
	}
}
