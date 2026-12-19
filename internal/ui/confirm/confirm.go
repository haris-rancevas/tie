package confirm

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"tie/config"
	"tie/internal/ui"
	"tie/internal/ui/theme"
)

const (
	yesKey       = "y"
	noKey        = "n"
	buttonGap    = " "
	contentTop   = 1
	contentLeft  = 2
	maxTextWidth = 48
	// textInset lines the text up with the button labels, which sit inside their own one-column padding.
	textInset = 1
	// The detail sits right under the question and the buttons a row further, so the text reads as one group.
	buttonsGapRows = 1
)

type Dialog struct {
	question, detail string
	choices          []config.MenuItem
	x, y             int
	hover            int
}

func New(question, detail string, choices []config.MenuItem) *Dialog {
	return &Dialog{question: question, detail: detail, choices: choices, hover: -1}
}

func (d *Dialog) SetQuestion(question string) { d.question = question }

func (d *Dialog) Place(screenW, screenH int) {
	box := d.View()
	d.x = max(0, (screenW-lipgloss.Width(box))/2)
	d.y = max(0, (screenH-lipgloss.Height(box))/2)
}

func (d *Dialog) Position() (x, y int) { return d.x, d.y }

func (d *Dialog) Key(msg tea.KeyMsg) (action string, done bool) {
	if len(d.choices) == 0 {
		return "", false
	}

	switch msg.String() {
	case yesKey, "enter":
		return d.choices[0].Action, true
	case noKey, "esc":
		return "", true
	}

	return "", false
}

func (d *Dialog) Mouse(msg tea.MouseMsg) (action string, done bool) {
	d.hover = d.buttonAt(msg.X, msg.Y)

	if !ui.IsLeftClick(msg) || d.hover < 0 {
		return "", false
	}

	return d.choices[d.hover].Action, true
}

func (d *Dialog) text() []string {
	muted := lipgloss.NewStyle().Foreground(theme.Muted)

	question := lipgloss.NewStyle().Foreground(theme.Fg).Bold(true).Render(wrap(d.question))

	if d.detail == "" {
		return []string{question}
	}

	return []string{question, muted.Render(wrap(d.detail))}
}

func wrap(s string) string { return ansi.Wrap(s, maxTextWidth, " ") }

func (d *Dialog) buttonsRow() int {
	return d.y + contentTop + lipgloss.Height(strings.Join(d.text(), "\n")) + buttonsGapRows
}

func (d *Dialog) buttonAt(x, y int) int {
	if y != d.buttonsRow() {
		return -1
	}

	for i, span := range d.buttonSpans() {
		if span.Contains(x) {
			return i
		}
	}

	return -1
}

// buttonSpans lays the buttons out left to right, except one marked apart, which goes to the right edge.
func (d *Dialog) buttonSpans() []ui.Span {
	spans := make([]ui.Span, len(d.choices))
	left := d.x + contentLeft
	x := left

	for i, choice := range d.choices {
		width := lipgloss.Width(d.buttonStyle(i).Render(choice.Label))

		if choice.Apart {
			x = max(x, left+lipgloss.Width(d.textBlock())-width)
		}

		spans[i] = ui.Span{Start: x, End: x + width}
		x = spans[i].End + len(buttonGap)
	}

	return spans
}

func (d *Dialog) textBlock() string {
	return lipgloss.NewStyle().Padding(0, textInset).Render(strings.Join(d.text(), "\n"))
}

func (d *Dialog) buttons() string {
	row, end := "", d.x+contentLeft

	for i, span := range d.buttonSpans() {
		row += strings.Repeat(" ", span.Start-end) + d.buttonStyle(i).Render(d.choices[i].Label)
		end = span.End
	}

	return row
}

func (d *Dialog) View() string {
	body := d.textBlock()

	if len(d.choices) > 0 {
		body += strings.Repeat("\n", buttonsGapRows+1) + d.buttons()
	}

	return theme.Modal().Padding(0, 1).Render(body)
}

func (d *Dialog) buttonStyle(i int) lipgloss.Style { return theme.Button(i == 0, i == d.hover) }

func (d *Dialog) HasButtonAt(x, y int) bool { return d.buttonAt(x, y) >= 0 }
